package meta

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"

	"xeem/api/internal/audit"
	"xeem/api/internal/db"
	"xeem/api/internal/httpx"
)

// Service operates on object/field definitions.
type Service struct{ Store *db.Store }

type ObjectView struct {
	Key    string      `json:"key"`
	Label  string      `json:"label"`
	IsCore bool        `json:"is_core"`
	Fields []FieldView `json:"fields"`
}

type FieldView struct {
	Key      string `json:"key"`
	Label    string `json:"label"`
	Type     string `json:"type"`
	Required bool   `json:"required"`
	IsCore   bool   `json:"is_core"`
}

// EnsureCore registers core objects if missing. Idempotent.
// EnsureCoreTx is the same inside a caller transaction (no new tx).
func EnsureCoreTx(ctx context.Context, tx pgx.Tx, tenantID string) error {
	core := []ObjectView{
		{Key: "employee", Label: "Employee", IsCore: true, Fields: []FieldView{
			{Key: "first_name", Label: "First name", Type: "text", Required: true, IsCore: true},
			{Key: "last_name", Label: "Last name", Type: "text", Required: true, IsCore: true},
		}},
		{Key: "invoice", Label: "Invoice", IsCore: true, Fields: []FieldView{
			{Key: "number", Label: "Number", Type: "text", Required: true, IsCore: true},
		}},
	}
	for _, o := range core {
		if _, err := tx.Exec(ctx, `
			insert into object_defs (tenant_id, key, label, is_core) values ($1,$2,$3,$4)
			on conflict (tenant_id, key) do nothing`, tenantID, o.Key, o.Label, o.IsCore); err != nil {
			return err
		}
		for _, f := range o.Fields {
			if _, err := tx.Exec(ctx, `
				insert into field_defs (tenant_id, object_key, key, label, type, required, is_core)
				values ($1,$2,$3,$4,$5,$6,$7)
				on conflict (tenant_id, object_key, key) do nothing`,
				tenantID, o.Key, f.Key, f.Label, f.Type, f.Required, f.IsCore); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Service) EnsureCore(ctx context.Context) error {
	tenantID := httpx.TenantID(ctx)
	userID := httpx.UserID(ctx)
	return s.Store.WithTenant(ctx, tenantID, userID, func(tx pgx.Tx) error {
		return EnsureCoreTx(ctx, tx, tenantID)
	})
}

// ListObjects returns objects with their fields.
func (s *Service) ListObjects(ctx context.Context) ([]ObjectView, error) {
	tenantID := httpx.TenantID(ctx)
	userID := httpx.UserID(ctx)
	byKey := map[string]*ObjectView{}
	var order []string
	err := s.Store.WithTenant(ctx, tenantID, userID, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			select od.key, od.label, od.is_core, coalesce(fd.key,''), coalesce(fd.label,''), coalesce(fd.type,''), coalesce(fd.required,false), coalesce(fd.is_core,false)
			from object_defs od left join field_defs fd on fd.tenant_id=od.tenant_id and fd.object_key=od.key
			where od.tenant_id=$1 or od.tenant_id is null
			order by od.key, fd.key`, tenantID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var key, label, fkey, flabel, ftype string
			var iscore, freq, fcore bool
			if err := rows.Scan(&key, &label, &iscore, &fkey, &flabel, &ftype, &freq, &fcore); err != nil {
				return err
			}
			o, ok := byKey[key]
			if !ok {
				o = &ObjectView{Key: key, Label: label, IsCore: iscore}
				byKey[key] = o
				order = append(order, key)
			}
			if fkey != "" {
				o.Fields = append(o.Fields, FieldView{Key: fkey, Label: flabel, Type: ftype, Required: freq, IsCore: fcore})
			}
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	out := make([]ObjectView, 0, len(order))
	for _, k := range order {
		out = append(out, *byKey[k])
	}
	return out, nil
}

// AddField adds a custom field to an object. No schema change needed.
func (s *Service) AddField(ctx context.Context, objectKey, key, label, typ string, required bool) error {
	if objectKey == "" || key == "" || label == "" {
		return httpx.BadRequest("object, key, label required")
	}
	switch typ {
	case "text", "number", "bool", "date", "money", "json":
	default:
		return httpx.BadRequest("invalid field type")
	}
	tenantID := httpx.TenantID(ctx)
	userID := httpx.UserID(ctx)
	return s.Store.WithTenant(ctx, tenantID, userID, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			insert into field_defs (tenant_id, object_key, key, label, type, required, is_core)
			values ($1,$2,$3,$4,$5,$6,false)
			on conflict (tenant_id, object_key, key) do nothing`,
			tenantID, objectKey, key, label, typ, required)
		if err != nil {
			return err
		}
		return audit.Write(ctx, tx, tenantID, "meta.add_field", "field_def", objectKey+"."+key, nil,
			map[string]any{"type": typ, "required": required})
	})
}

// ValidateCustom checks custom JSON against field_defs for an object.
// Unknown keys are rejected. Required fields must be present and non-empty.
func ValidateCustom(ctx context.Context, tx pgx.Tx, tenantID, objectKey string, custom map[string]any) error {
	rows, err := tx.Query(ctx, `
		select key, type, required, is_core from field_defs
		where (tenant_id=$1 or tenant_id is null) and object_key=$2`, tenantID, objectKey)
	if err != nil {
		return err
	}
	defer rows.Close()
	if !rows.Next() {
		// No field definitions registered yet: accept any custom fields.
		// (Core fields are registered by EnsureCore before validation.)
		return nil
	}
	defs := map[string]struct {
		typ    string
		req    bool
		iscore bool
	}{}
	for {
		var k, typ string
		var req, iscore bool
		if err := rows.Scan(&k, &typ, &req, &iscore); err != nil {
			return err
		}
		defs[k] = struct {
			typ    string
			req    bool
			iscore bool
		}{typ, req, iscore}
		if !rows.Next() {
			break
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for k, v := range custom {
		d, ok := defs[k]
		if !ok {
			return httpx.BadRequest(fmt.Sprintf("unknown custom field %q", k))
		}
		if v == nil {
			continue
		}
		switch d.typ {
		case "text", "date":
			if _, ok := v.(string); !ok {
				return httpx.BadRequest(fmt.Sprintf("field %s must be text", k))
			}
		case "number", "money":
			switch v.(type) {
			case float64, json.Number, int, int64:
			default:
				return httpx.BadRequest(fmt.Sprintf("field %s must be a number", k))
			}
		case "bool":
			if _, ok := v.(bool); !ok {
				return httpx.BadRequest(fmt.Sprintf("field %s must be boolean", k))
			}
		}
	}
	for k, d := range defs {
		if d.req && d.iscore {
			v, ok := custom[k]
			if !ok || v == nil || v == "" {
				return httpx.BadRequest(fmt.Sprintf("field %s is required", k))
			}
		}
	}
	return nil
}
