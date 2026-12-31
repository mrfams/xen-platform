package hr

import (
	"context"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/audit"
	"flow/api/internal/httpx"
	"flow/api/internal/refdata"
)

// Platform coverage: history, import/export, integration, backup/restore,
// notifications, alerts, delegation, permissions, bulk operations,
// translation, simulation, retention, legal holds, consent, DSR, locked
// periods, timezone handling and agent proposals.

func (s *Service) WriteHistory(ctx context.Context, tx pgx.Tx, objectType, objectID, action string, detail map[string]any) error {
	raw, _ := json.Marshal(detail)
	_, err := tx.Exec(ctx, `insert into hr_object_history (tenant_id, object_type, object_id, action, detail, actor_id)
		values ($1,$2,$3,$4,$5::jsonb,nullif($6,'')::uuid)`,
		httpx.TenantID(ctx), objectType, objectID, action, string(raw), httpx.UserID(ctx))
	return err
}

func (s *Service) ListHistory(ctx context.Context, objectType, objectID string) ([]map[string]any, error) {
	return s.rows(ctx, `select id, object_type, object_id, action, detail, coalesce(actor_id::text,'') as actor_id, created_at::text
		from hr_object_history where tenant_id=$1 and ($2='' or object_type=$2) and ($3='' or object_id=$3)
		order by created_at desc limit 500`, httpx.TenantID(ctx), objectType, objectID)
}

// ---------- import / migration ----------

type HRImportResult struct {
	BatchID    string   `json:"batch_id"`
	Total      int      `json:"total"`
	Ok         int      `json:"ok"`
	Failed     int      `json:"failed"`
	Errors     []string `json:"errors"`
	Idempotent bool     `json:"idempotent"`
}

func (s *Service) ImportHR(ctx context.Context, kind, externalSystem, idempotencyKey string, rows []map[string]string, strict bool) (HRImportResult, error) {
	if err := noAgent(ctx); err != nil {
		return HRImportResult{}, err
	}
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return HRImportResult{}, err
	}
	kind = strings.ToLower(strings.TrimSpace(kind))
	switch kind {
	case "departments", "employees", "entities":
	default:
		return HRImportResult{}, httpx.BadRequest("kind must be departments, employees or entities")
	}
	res := HRImportResult{Total: len(rows), Errors: []string{}}
	if idempotencyKey != "" {
		replay := false
		_ = s.tenant(ctx, func(tx pgx.Tx) error {
			var errsRaw []byte
			qerr := tx.QueryRow(ctx, `select id::text, total_rows, ok_rows, failed_rows, errors from hr_import_batches
				where tenant_id=$1 and kind=$2 and idempotency_key=$3`, httpx.TenantID(ctx), kind, idempotencyKey).
				Scan(&res.BatchID, &res.Total, &res.Ok, &res.Failed, &errsRaw)
			if qerr != nil {
				return nil
			}
			_ = json.Unmarshal(errsRaw, &res.Errors)
			res.Idempotent = true
			replay = true
			return nil
		})
		if replay {
			return res, nil
		}
	}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		tid := httpx.TenantID(ctx)
		createdByCode := map[string]string{}
		var createdIDs []string
		fail := func(i int, msg string) error {
			res.Failed++
			res.Errors = append(res.Errors, fmt.Sprintf("row %d: %s", i+1, msg))
			return nil
		}
		for i, row := range rows {
			clean := map[string]string{}
			for k, v := range row {
				clean[strings.ToLower(strings.TrimSpace(k))] = strings.TrimSpace(v)
			}
			switch kind {
			case "departments":
				name := clean["name"]
				code := strings.ToUpper(clean["code"])
				if name == "" || code == "" {
					if strict {
						return httpx.BadRequest(fmt.Sprintf("row %d: department name and code required", i+1))
					}
					_ = fail(i, "department name and code required")
					continue
				}
				var existing string
				_ = tx.QueryRow(ctx, `select coalesce(id::text,'') from departments where tenant_id=$1 and code=$2`, tid, code).Scan(&existing)
				if existing != "" {
					if strict {
						return httpx.BadRequest(fmt.Sprintf("row %d: duplicate department code %s", i+1, code))
					}
					_ = fail(i, "duplicate department code "+code)
					continue
				}
				parentID := ""
				if pc := strings.ToUpper(clean["parent_code"]); pc != "" {
					parentID = createdByCode[pc]
					if parentID == "" {
						_ = tx.QueryRow(ctx, `select coalesce(id::text,'') from departments where tenant_id=$1 and code=$2`, tid, pc).Scan(&parentID)
					}
					if parentID == "" {
						if strict {
							return httpx.BadRequest(fmt.Sprintf("row %d: parent code %s not found", i+1, pc))
						}
						_ = fail(i, "parent code "+pc+" not found")
						continue
					}
				}
				if externalSystem != "" && clean["external_id"] != "" {
					if mapped, ok := s.findExternalMapping(ctx, tx, externalSystem, "departments", clean["external_id"]); ok {
						if _, err := tx.Exec(ctx, `update departments set name=$3 where tenant_id=$1 and id=$2::uuid`, tid, mapped, name); err != nil {
							return err
						}
						_ = s.upsertExternalMapping(ctx, tx, externalSystem, "departments", clean["external_id"], mapped)
						createdByCode[code] = mapped
						res.Ok++
						continue
					}
				}
				var id string
				if err := tx.QueryRow(ctx, `insert into departments (tenant_id, name, code, parent_id) values ($1,$2,$3,nullif($4,'')::uuid) returning id::text`,
					tid, name, code, parentID).Scan(&id); err != nil {
					if strict {
						return err
					}
					_ = fail(i, err.Error())
					continue
				}
				createdByCode[code] = id
				createdIDs = append(createdIDs, id)
				res.Ok++
				_ = s.WriteHistory(ctx, tx, "department", id, "import", map[string]any{"code": code})
				if externalSystem != "" && clean["external_id"] != "" {
					if err := s.upsertExternalMapping(ctx, tx, externalSystem, "departments", clean["external_id"], id); err != nil {
						return err
					}
				}
			case "entities":
				name := clean["name"]
				code := strings.ToUpper(clean["code"])
				if name == "" || code == "" {
					if strict {
						return httpx.BadRequest(fmt.Sprintf("row %d: entity name and code required", i+1))
					}
					_ = fail(i, "entity name and code required")
					continue
				}
				var existing string
				_ = tx.QueryRow(ctx, `select coalesce(id::text,'') from legal_entities where tenant_id=$1 and code=$2`, tid, code).Scan(&existing)
				if existing != "" {
					if strict {
						return httpx.BadRequest(fmt.Sprintf("row %d: duplicate entity code %s", i+1, code))
					}
					_ = fail(i, "duplicate entity code "+code)
					continue
				}
				country := refdata.NormalizeCountry(clean["country"])
				currency := refdata.NormalizeCurrency(clean["currency"])
				if country == "" || currency == "" {
					_ = tx.QueryRow(ctx, `select country, currency from tenants where id=$1`, tid).Scan(&country, &currency)
				}
				var cerr error
				if country, cerr = refdata.CheckCountry(country, false); cerr != nil {
					if strict {
						return httpx.BadRequest(fmt.Sprintf("row %d: %s", i+1, cerr.Error()))
					}
					_ = fail(i, cerr.Error())
					continue
				}
				if currency, cerr = refdata.CheckCurrency(currency, false); cerr != nil {
					if strict {
						return httpx.BadRequest(fmt.Sprintf("row %d: %s", i+1, cerr.Error()))
					}
					_ = fail(i, cerr.Error())
					continue
				}
				if externalSystem != "" && clean["external_id"] != "" {
					if mapped, ok := s.findExternalMapping(ctx, tx, externalSystem, "entities", clean["external_id"]); ok {
						if _, err := tx.Exec(ctx, `update legal_entities set name=$3 where tenant_id=$1 and id=$2::uuid`, tid, mapped, name); err != nil {
							return err
						}
						_ = s.upsertExternalMapping(ctx, tx, externalSystem, "entities", clean["external_id"], mapped)
						createdByCode[code] = mapped
						res.Ok++
						continue
					}
				}
				var id string
				if err := tx.QueryRow(ctx, `insert into legal_entities (tenant_id, code, name, country, currency) values ($1,$2,$3,$4,$5) returning id::text`,
					tid, code, name, country, currency).Scan(&id); err != nil {
					if strict {
						return err
					}
					_ = fail(i, err.Error())
					continue
				}
				createdByCode[code] = id
				createdIDs = append(createdIDs, id)
				res.Ok++
				_ = s.WriteHistory(ctx, tx, "legal_entity", id, "import", map[string]any{"code": code})
				if externalSystem != "" && clean["external_id"] != "" {
					if err := s.upsertExternalMapping(ctx, tx, externalSystem, "entities", clean["external_id"], id); err != nil {
						return err
					}
				}
			case "employees":
				first, last := clean["first_name"], clean["last_name"]
				if first == "" || last == "" {
					if strict {
						return httpx.BadRequest(fmt.Sprintf("row %d: first_name and last_name required", i+1))
					}
					_ = fail(i, "first_name and last_name required")
					continue
				}
				email := strings.ToLower(clean["email"])
				if email != "" {
					var dup int
					_ = tx.QueryRow(ctx, `select count(*) from employees where tenant_id=$1 and lower(coalesce(email,''))=$2`, tid, email).Scan(&dup)
					if dup > 0 && strict {
						return httpx.BadRequest(fmt.Sprintf("row %d: duplicate employee email %s", i+1, email))
					}
				}
				deptID := ""
				if dc := strings.ToUpper(clean["department_code"]); dc != "" {
					_ = tx.QueryRow(ctx, `select coalesce(id::text,'') from departments where tenant_id=$1 and code=$2`, tid, dc).Scan(&deptID)
					if deptID == "" {
						if strict {
							return httpx.BadRequest(fmt.Sprintf("row %d: department code %s not found", i+1, dc))
						}
						_ = fail(i, "department code "+dc+" not found")
						continue
					}
				}
				start := clean["start_date"]
				if start == "" {
					start = time.Now().UTC().Format("2006-01-02")
				}
				if !validDate(start) {
					if strict {
						return httpx.BadRequest(fmt.Sprintf("row %d: start_date must be YYYY-MM-DD", i+1))
					}
					_ = fail(i, "start_date must be YYYY-MM-DD")
					continue
				}
				var dupFlag bool
				if email != "" {
					_ = tx.QueryRow(ctx, `select exists(select 1 from employees where tenant_id=$1 and lower(coalesce(email,''))=$2)`, tid, email).Scan(&dupFlag)
				}
				if externalSystem != "" && clean["external_id"] != "" {
					if mapped, ok := s.findExternalMapping(ctx, tx, externalSystem, "employees", clean["external_id"]); ok {
						if _, err := tx.Exec(ctx, `update employees set first_name=$3, last_name=$4, job_title=nullif($5,'') where tenant_id=$1 and id=$2::uuid`, tid, mapped, first, last, clean["job_title"]); err != nil {
							return err
						}
						_ = s.upsertExternalMapping(ctx, tx, externalSystem, "employees", clean["external_id"], mapped)
						createdIDs = append(createdIDs, mapped)
						res.Ok++
						continue
					}
				}
				var id string
				if err := tx.QueryRow(ctx, `insert into employees (tenant_id, first_name, last_name, email, job_title, employee_number, department_id, status, start_date, possible_duplicate)
					values ($1,$2,$3,nullif($4,''),nullif($5,''),nullif($6,''),nullif($7,'')::uuid,'active',$8::date,$9) returning id::text`,
					tid, first, last, email, clean["job_title"], strings.ToUpper(clean["employee_number"]), deptID, start, dupFlag).Scan(&id); err != nil {
					if strict {
						return err
					}
					_ = fail(i, err.Error())
					continue
				}
				createdIDs = append(createdIDs, id)
				res.Ok++
				_ = s.WriteHistory(ctx, tx, "employee", id, "import", map[string]any{"email": email})
				if externalSystem != "" && clean["external_id"] != "" {
					if err := s.upsertExternalMapping(ctx, tx, externalSystem, "employees", clean["external_id"], id); err != nil {
						return err
					}
				}
			}
		}
		if res.Failed > 0 {
			res.Idempotent = false
		}
		errsJSON, _ := json.Marshal(res.Errors)
		idsJSON, _ := json.Marshal(createdIDs)
		status := "completed"
		if res.Failed > 0 {
			status = "completed_with_errors"
		}
		if err := tx.QueryRow(ctx, `insert into hr_import_batches (tenant_id, kind, status, total_rows, ok_rows, failed_rows, idempotency_key, errors, result)
			values ($1,$2,$3,$4,$5,$6,$7,$8::jsonb,$9::jsonb) returning id::text`,
			tid, kind, status, res.Total, res.Ok, res.Failed, idempotencyKey, string(errsJSON), string(idsJSON)).Scan(&res.BatchID); err != nil {
			return err
		}
		return audit.Write(ctx, tx, tid, "hr.import", kind, res.BatchID, nil,
			map[string]any{"total": res.Total, "ok": res.Ok, "failed": res.Failed})
	})
	if err != nil {
		return HRImportResult{}, err
	}
	return res, nil
}

func (s *Service) findExternalMapping(ctx context.Context, tx pgx.Tx, system, entity, externalID string) (string, bool) {
	var mapped string
	qerr := tx.QueryRow(ctx, `select coalesce(mapped_id::text,'') from hr_external_sync
		where tenant_id=$1 and system=$2 and entity=$3 and lower(external_id)=lower($4)`,
		httpx.TenantID(ctx), system, entity, externalID).Scan(&mapped)
	if qerr != nil || mapped == "" {
		return "", false
	}
	return mapped, true
}

func (s *Service) upsertExternalMapping(ctx context.Context, tx pgx.Tx, system, entity, externalID, mappedID string) error {
	var existing string
	qerr := tx.QueryRow(ctx, `select coalesce(mapped_id::text,'') from hr_external_sync
		where tenant_id=$1 and system=$2 and entity=$3 and lower(external_id)=lower($4)`,
		httpx.TenantID(ctx), system, entity, externalID).Scan(&existing)
	if qerr == nil && existing != "" {
		if existing != mappedID {
			// Same case-insensitive external identifier maps to one record.
			_, err := tx.Exec(ctx, `update hr_external_sync set mapped_id=$5::uuid, last_synced_at=now()
				where tenant_id=$1 and system=$2 and entity=$3 and lower(external_id)=lower($4)`,
				httpx.TenantID(ctx), system, entity, externalID, mappedID)
			return err
		}
		_, err := tx.Exec(ctx, `update hr_external_sync set last_synced_at=now() where tenant_id=$1 and system=$2 and entity=$3 and lower(external_id)=lower($4)`,
			httpx.TenantID(ctx), system, entity, externalID)
		return err
	}
	_, err := tx.Exec(ctx, `insert into hr_external_sync (tenant_id, system, entity, external_id, mapped_id) values ($1,$2,$3,$4,$5::uuid)`,
		httpx.TenantID(ctx), system, entity, externalID, mappedID)
	return err
}

// ---------- export ----------

func (s *Service) ExportHR(ctx context.Context, kind string) ([]map[string]any, string, error) {
	if err := noAgent(ctx); err != nil {
		return nil, "", err
	}
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return nil, "", err
	}
	kind = strings.ToLower(strings.TrimSpace(kind))
	var data []map[string]any
	var err error
	switch kind {
	case "employees":
		data, err = s.rows(ctx, `select id::text, first_name, last_name, coalesce(email,'') as email, coalesce(phone,'') as phone,
			coalesce(job_title,'') as job_title, coalesce(employee_number,'') as employee_number,
			coalesce(department_id::text,'') as department_id, status, start_date::text
			from employees where tenant_id=$1 order by last_name, first_name limit 5000`, httpx.TenantID(ctx))
	case "departments":
		data, err = s.rows(ctx, `select id::text, name, coalesce(code,'') as code, coalesce(parent_id::text,'') as parent_id
			from departments where tenant_id=$1 order by name limit 5000`, httpx.TenantID(ctx))
	case "entities":
		data, err = s.rows(ctx, `select id::text, code, name, country, currency, active from legal_entities where tenant_id=$1 order by code limit 5000`, httpx.TenantID(ctx))
	case "positions":
		data, err = s.rows(ctx, `select id::text, code, title, coalesce(department_id::text,'') as department_id, active from positions where tenant_id=$1 order by code limit 5000`, httpx.TenantID(ctx))
	case "org", "organization":
		data, err = s.rows(ctx, `select id::text, code, name, country, currency, active from legal_entities where tenant_id=$1 order by code limit 5000`, httpx.TenantID(ctx))
	default:
		return nil, "", httpx.BadRequest("kind must be employees, departments, entities, positions or org")
	}
	if err != nil {
		return nil, "", err
	}
	// Ordinary exports never include bank, salary, national id or date of birth.
	var sb strings.Builder
	w := csv.NewWriter(&sb)
	if len(data) > 0 {
		cols := make([]string, 0, len(data[0]))
		for k := range data[0] {
			cols = append(cols, k)
		}
		// stable column order
		order := map[string]int{"id": 0, "name": 1, "first_name": 1, "code": 1, "last_name": 2, "title": 2,
			"email": 3, "job_title": 3, "country": 3, "phone": 4, "department_id": 4, "currency": 4,
			"employee_number": 5, "parent_id": 5, "active": 5, "status": 6, "start_date": 7}
		sortStrings(cols)
		_ = w.Write(cols)
		for _, row := range data {
			rec := make([]string, 0, len(cols))
			for _, c := range cols {
				rec = append(rec, fmt.Sprint(row[c]))
			}
			_ = w.Write(rec)
		}
		_ = order
	}
	w.Flush()
	_ = s.tenant(ctx, func(tx pgx.Tx) error {
		_, e := tx.Exec(ctx, `insert into hr_export_jobs (tenant_id, kind, format, row_count, sensitive_excluded, created_by)
			values ($1,$2,'csv',$3,true,nullif($4,'')::uuid)`, httpx.TenantID(ctx), kind, len(data), httpx.UserID(ctx))
		if e != nil {
			return e
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "hr.export", kind, "", nil, map[string]any{"rows": len(data)})
	})
	return data, sb.String(), nil
}

func sortStrings(xs []string) {
	for i := 1; i < len(xs); i++ {
		for j := i; j > 0 && xs[j] < xs[j-1]; j-- {
			xs[j], xs[j-1] = xs[j-1], xs[j]
		}
	}
}

// ---------- webhooks, integrations, external sync ----------

func (s *Service) RegisterHRWebhook(ctx context.Context, url string, events []string) (string, error) {
	if err := noAgent(ctx); err != nil {
		return "", err
	}
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return "", err
	}
	url = strings.TrimSpace(url)
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		return "", httpx.BadRequest("webhook url must start with http:// or https://")
	}
	if len(events) == 0 {
		return "", httpx.BadRequest("at least one event is required")
	}
	raw, _ := json.Marshal(events)
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `insert into hr_webhooks (tenant_id, url, events) values ($1,$2,$3::jsonb) returning id::text`,
			httpx.TenantID(ctx), url, string(raw)).Scan(&id); err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "hr.webhook.register", "hr_webhook", id, nil, map[string]any{"url": url, "events": events})
	})
	return id, err
}

func (s *Service) DispatchHRWebhook(ctx context.Context, event string, payload map[string]any) (string, error) {
	if err := noAgent(ctx); err != nil {
		return "", err
	}
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return "", err
	}
	raw, _ := json.Marshal(payload)
	first := ""
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `select id::text, events from hr_webhooks where tenant_id=$1 and active`, httpx.TenantID(ctx))
		if err != nil {
			return err
		}
		type hook struct {
			id string
			ev []string
		}
		var hooks []hook
		for rows.Next() {
			var h hook
			var evRaw []byte
			if err := rows.Scan(&h.id, &evRaw); err != nil {
				rows.Close()
				return err
			}
			_ = json.Unmarshal(evRaw, &h.ev)
			hooks = append(hooks, h)
		}
		rows.Close()
		for _, h := range hooks {
			match := len(h.ev) == 0
			for _, e := range h.ev {
				if e == event || e == "*" {
					match = true
				}
			}
			if !match {
				continue
			}
			var id string
			if err := tx.QueryRow(ctx, `insert into hr_webhook_deliveries (tenant_id, webhook_id, event, payload, status)
				values ($1,$2,$3,$4::jsonb,'queued') returning id::text`, httpx.TenantID(ctx), h.id, event, string(raw)).Scan(&id); err != nil {
				return err
			}
			if first == "" {
				first = id
			}
		}
		return nil
	})
	return first, err
}

func (s *Service) ListHRWebhookDeliveries(ctx context.Context) ([]map[string]any, error) {
	return s.rows(ctx, `select id, coalesce(webhook_id::text,'') as webhook_id, event, payload, status, attempts, created_at::text
		from hr_webhook_deliveries where tenant_id=$1 order by created_at desc limit 200`, httpx.TenantID(ctx))
}

func (s *Service) ConnectExternalSystem(ctx context.Context, system string) (string, error) {
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return "", err
	}
	system = strings.TrimSpace(system)
	if system == "" {
		return "", httpx.BadRequest("system required")
	}
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `insert into hr_integration_connections (tenant_id, system) values ($1,$2) returning id::text`,
			httpx.TenantID(ctx), system).Scan(&id); err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "hr.integration.connect", "integration", id, nil, map[string]any{"system": system})
	})
	return id, err
}

func (s *Service) SyncExternalRecord(ctx context.Context, system, entity, externalID string, data map[string]string) (string, error) {
	if system == "" || entity == "" || externalID == "" {
		return "", httpx.BadRequest("system, entity and external_id required")
	}
	row := map[string]string{}
	for k, v := range data {
		row[k] = v
	}
	row["external_id"] = externalID
	if _, err := s.ImportHR(ctx, entity, system, "", []map[string]string{row}, false); err != nil {
		return "", err
	}
	var mapped string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select coalesce(mapped_id::text,'') from hr_external_sync
			where tenant_id=$1 and system=$2 and entity=$3 and lower(external_id)=lower($4)`,
			httpx.TenantID(ctx), system, entity, externalID).Scan(&mapped)
	})
	return mapped, err
}

// ---------- backup / restore ----------

func (s *Service) BackupHR(ctx context.Context, label string) (string, error) {
	if err := noAgent(ctx); err != nil {
		return "", err
	}
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return "", err
	}
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		tid := httpx.TenantID(ctx)
		qs := map[string]string{
			"entities":    `select coalesce(jsonb_agg(to_jsonb(x)),'[]'::jsonb) from (select id, code, name, country, currency, active from legal_entities where tenant_id=$1) x`,
			"departments": `select coalesce(jsonb_agg(to_jsonb(x)),'[]'::jsonb) from (select id, name, code, parent_id, entity_id from departments where tenant_id=$1) x`,
			"positions":   `select coalesce(jsonb_agg(to_jsonb(x)),'[]'::jsonb) from (select id, code, title, department_id, entity_id, active from positions where tenant_id=$1) x`,
			"employees":   `select coalesce(jsonb_agg(to_jsonb(x)),'[]'::jsonb) from (select id, first_name, last_name, email, phone, status, start_date, job_title, employee_number, department_id, legal_entity_id, worker_type, location from employees where tenant_id=$1) x`,
		}
		payload := map[string]json.RawMessage{}
		for k, q := range qs {
			var raw []byte
			if err := tx.QueryRow(ctx, q, tid).Scan(&raw); err != nil {
				return err
			}
			payload[k] = json.RawMessage(raw)
		}
		body, _ := json.Marshal(payload)
		if err := tx.QueryRow(ctx, `insert into hr_backups (tenant_id, label, status, payload, created_by)
			values ($1,$2,'completed',$3::jsonb,nullif($4,'')::uuid) returning id::text`,
			tid, label, string(body), httpx.UserID(ctx)).Scan(&id); err != nil {
			return err
		}
		return audit.Write(ctx, tx, tid, "hr.backup", "hr_backup", id, nil, map[string]any{"label": label})
	})
	return id, err
}

func (s *Service) RestoreHRBackup(ctx context.Context, backupID string) (int, error) {
	if err := noAgent(ctx); err != nil {
		return 0, err
	}
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return 0, err
	}
	total := 0
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		tid := httpx.TenantID(ctx)
		var raw []byte
		if err := tx.QueryRow(ctx, `select payload from hr_backups where tenant_id=$1 and id=$2`, tid, backupID).Scan(&raw); err != nil {
			return httpx.NotFound("backup not found")
		}
		var payload map[string]json.RawMessage
		if err := json.Unmarshal(raw, &payload); err != nil {
			return err
		}
		steps := []string{
			`insert into legal_entities (id, tenant_id, code, name, country, currency, active)
			 select (e->>'id')::uuid, $1, e->>'code', e->>'name', coalesce(e->>'country',''), coalesce(e->>'currency',''), coalesce((e->>'active')::boolean,true)
			 from jsonb_array_elements($2::jsonb) e on conflict do nothing`,
			`insert into departments (id, tenant_id, name, code, parent_id, entity_id)
			 select (e->>'id')::uuid, $1, e->>'name', nullif(e->>'code',''), nullif(e->>'parent_id','')::uuid, nullif(e->>'entity_id','')::uuid
			 from jsonb_array_elements($2::jsonb) e on conflict do nothing`,
			`insert into positions (id, tenant_id, code, title, department_id, entity_id, active)
			 select (e->>'id')::uuid, $1, e->>'code', e->>'title', nullif(e->>'department_id','')::uuid,
			   (select id from legal_entities where id=nullif(e->>'entity_id','')::uuid and tenant_id=$1), coalesce((e->>'active')::boolean,true)
			 from jsonb_array_elements($2::jsonb) e on conflict do nothing`,
			`insert into employees (id, tenant_id, first_name, last_name, email, phone, status, start_date, job_title, employee_number, department_id, legal_entity_id, worker_type, location)
			 select (e->>'id')::uuid, $1, e->>'first_name', e->>'last_name', nullif(e->>'email',''), nullif(e->>'phone',''),
			   coalesce(nullif(e->>'status',''),'active'), coalesce((e->>'start_date')::date, current_date), nullif(e->>'job_title',''),
			   nullif(e->>'employee_number',''),
			   (select id from departments where id=nullif(e->>'department_id','')::uuid and tenant_id=$1),
			   (select id from legal_entities where id=nullif(e->>'legal_entity_id','')::uuid and tenant_id=$1),
			   coalesce(e->>'worker_type',''), coalesce(e->>'location','')
			 from jsonb_array_elements($2::jsonb) e on conflict do nothing`,
		}
		keys := []string{"entities", "departments", "positions", "employees"}
		for i, q := range steps {
			b := payload[keys[i]]
			if len(b) == 0 || string(b) == "[]" {
				continue
			}
			tag, err := tx.Exec(ctx, q, tid, string(b))
			if err != nil {
				return err
			}
			total += int(tag.RowsAffected())
		}
		if _, err := tx.Exec(ctx, `update hr_backups set restored_at=now() where tenant_id=$1 and id=$2`, tid, backupID); err != nil {
			return err
		}
		return audit.Write(ctx, tx, tid, "hr.restore", "hr_backup", backupID, nil, map[string]any{"restored_rows": total})
	})
	return total, err
}

func (s *Service) BackupExists(ctx context.Context, id string) (bool, error) {
	var ok bool
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select exists(select 1 from hr_backups where tenant_id=$1 and id=$2)`, httpx.TenantID(ctx), id).Scan(&ok)
	})
	return ok, err
}

// ---------- notifications and alerts ----------

type NotificationInput struct {
	RecipientUserID string `json:"recipient_user_id"`
	RecipientEmail  string `json:"recipient_email"`
	Kind            string `json:"kind"`
	Channel         string `json:"channel"`
	Subject         string `json:"subject"`
	Body            string `json:"body"`
	RefKind         string `json:"ref_kind"`
	RefID           string `json:"ref_id"`
	DedupeKey       string `json:"dedupe_key"`
}

func (s *Service) SendNotification(ctx context.Context, in NotificationInput) (string, error) {
	if in.RecipientUserID == "" && strings.TrimSpace(in.RecipientEmail) == "" {
		return "", httpx.BadRequest("recipient_user_id or recipient_email required")
	}
	if strings.TrimSpace(in.Subject) == "" {
		return "", httpx.BadRequest("subject required")
	}
	if in.Kind == "" {
		in.Kind = "general"
	}
	if in.Channel == "" {
		in.Channel = "in_app"
	}
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		if in.DedupeKey != "" {
			if err := tx.QueryRow(ctx, `select id::text from hr_notifications where tenant_id=$1 and dedupe_key=$2`,
				httpx.TenantID(ctx), in.DedupeKey).Scan(&id); err == nil && id != "" {
				return nil
			}
		}
		if err := tx.QueryRow(ctx, `insert into hr_notifications (tenant_id, recipient_user_id, recipient_email, kind, channel, subject, body, ref_kind, ref_id, dedupe_key, status, sent_at)
			values ($1,nullif($2,'')::uuid,$3,$4,$5,$6,$7,$8,$9,$10,'sent',now()) returning id::text`,
			httpx.TenantID(ctx), in.RecipientUserID, in.RecipientEmail, in.Kind, in.Channel, in.Subject, in.Body, in.RefKind, in.RefID, in.DedupeKey).Scan(&id); err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "hr.notify", "hr_notification", id, nil,
			map[string]any{"kind": in.Kind, "subject": in.Subject})
	})
	if err == nil && s.Push != nil && in.RecipientUserID != "" && id != "" {
		// Push is best effort: the in-app row above is the source of truth.
		_ = s.Push.NotifyUser(ctx, httpx.TenantID(ctx), in.RecipientUserID, strings.TrimSpace(in.Subject), in.Body)
	}
	return id, err
}

func (s *Service) ListNotifications(ctx context.Context) ([]map[string]any, error) {
	uid := httpx.UserID(ctx)
	return s.rows(ctx, `select id, coalesce(recipient_user_id::text,'') as recipient_user_id, recipient_email, kind, channel,
		subject, body, ref_kind, ref_id, status, coalesce(sent_at::text,'') as sent_at, coalesce(read_at::text,'') as read_at, created_at::text
		from hr_notifications where tenant_id=$1 and recipient_user_id::text=$2
		order by created_at desc limit 200`, httpx.TenantID(ctx), uid)
}

func (s *Service) AcknowledgeNotification(ctx context.Context, id string) error {
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `update hr_notifications set read_at=now(), status='read'
			where tenant_id=$1 and id=$2 and recipient_user_id=nullif($3,'')::uuid`, httpx.TenantID(ctx), id, httpx.UserID(ctx))
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.NotFound("notification not found")
		}
		return nil
	})
}

func (s *Service) RaiseHRAlert(ctx context.Context, kind, severity, title, detail, dedupeKey string) (string, bool, error) {
	if strings.TrimSpace(kind) == "" || strings.TrimSpace(title) == "" {
		return "", false, httpx.BadRequest("kind and title required")
	}
	if severity == "" {
		severity = "info"
	}
	if dedupeKey == "" {
		sum := sha256.Sum256([]byte(kind + "|" + title + "|" + detail))
		dedupeKey = hex.EncodeToString(sum[:16])
	}
	var id string
	created := false
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `select id::text from hr_alerts where tenant_id=$1 and dedupe_key=$2`,
			httpx.TenantID(ctx), dedupeKey).Scan(&id); err == nil && id != "" {
			return nil
		}
		if err := tx.QueryRow(ctx, `insert into hr_alerts (tenant_id, kind, severity, title, detail, dedupe_key)
			values ($1,$2,$3,$4,$5,$6) returning id::text`,
			httpx.TenantID(ctx), kind, severity, title, detail, dedupeKey).Scan(&id); err != nil {
			return err
		}
		created = true
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "hr.alert.raise", "hr_alert", id, nil, map[string]any{"kind": kind, "dedupe_key": dedupeKey})
	})
	return id, created, err
}

func (s *Service) ListHRAlerts(ctx context.Context) ([]map[string]any, error) {
	return s.rows(ctx, `select id, kind, severity, title, detail, dedupe_key, status, created_at::text, coalesce(resolved_at::text,'') as resolved_at
		from hr_alerts where tenant_id=$1 order by created_at desc limit 200`, httpx.TenantID(ctx))
}

// ---------- delegation, joint authority, permission inheritance ----------

type DelegationInput struct {
	FromUserID string `json:"from_user_id"`
	ToUserID   string `json:"to_user_id"`
	Scope      string `json:"scope"`
	StartsOn   string `json:"starts_on"`
	EndsOn     string `json:"ends_on"`
}

func (s *Service) CreateDelegation(ctx context.Context, in DelegationInput) (string, error) {
	if err := noAgent(ctx); err != nil {
		return "", err
	}
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return "", err
	}
	if in.FromUserID == "" {
		in.FromUserID = httpx.UserID(ctx)
	}
	if in.ToUserID == "" || in.ToUserID == in.FromUserID {
		return "", httpx.BadRequest("delegate must be a different user")
	}
	if in.StartsOn == "" || in.EndsOn == "" || !validDate(in.StartsOn) || !validDate(in.EndsOn) {
		return "", httpx.BadRequest("starts_on and ends_on must be YYYY-MM-DD")
	}
	if in.EndsOn < in.StartsOn {
		return "", httpx.BadRequest("ends_on cannot be before starts_on")
	}
	scope := strings.TrimSpace(in.Scope)
	if scope == "" {
		return "", httpx.BadRequest("scope required")
	}
	role := httpx.Role(ctx)
	if scope == "all" && role != "owner" && role != "admin" {
		return "", httpx.Forbidden("delegation cannot exceed the delegator's authority")
	}
	if strings.HasPrefix(scope, "department:") {
		did := strings.TrimPrefix(scope, "department:")
		var exists bool
		_ = s.tenant(ctx, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `select exists(select 1 from departments where tenant_id=$1 and id=$2::uuid)`, httpx.TenantID(ctx), did).Scan(&exists)
		})
		if !exists {
			return "", httpx.NotFound("department scope not found")
		}
	}
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		active := in.EndsOn >= time.Now().UTC().Format("2006-01-02")
		if err := tx.QueryRow(ctx, `insert into hr_delegations (tenant_id, from_user_id, to_user_id, scope, starts_on, ends_on, active, created_by)
			values ($1,$2::uuid,$3::uuid,$4,$5::date,$6::date,$7,nullif($8,'')::uuid) returning id::text`,
			httpx.TenantID(ctx), in.FromUserID, in.ToUserID, scope, in.StartsOn, in.EndsOn, active, httpx.UserID(ctx)).Scan(&id); err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "hr.delegation.create", "hr_delegation", id, nil,
			map[string]any{"from": in.FromUserID, "to": in.ToUserID, "scope": scope, "starts": in.StartsOn, "ends": in.EndsOn})
	})
	return id, err
}

func (s *Service) RevokeDelegation(ctx context.Context, id string) error {
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `update hr_delegations set active=false, revoked_at=now() where tenant_id=$1 and id=$2 and revoked_at is null`,
			httpx.TenantID(ctx), id)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.NotFound("delegation not found")
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "hr.delegation.revoke", "hr_delegation", id, nil, nil)
	})
}

func (s *Service) DelegationActive(ctx context.Context, fromUserID, toUserID, scope, onDate string) (bool, error) {
	if onDate == "" {
		onDate = time.Now().UTC().Format("2006-01-02")
	}
	if !validDate(onDate) {
		return false, httpx.BadRequest("on_date must be YYYY-MM-DD")
	}
	active := false
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select exists(select 1 from hr_delegations
			where tenant_id=$1 and from_user_id=$2::uuid and to_user_id=$3::uuid and active and revoked_at is null
			  and ($4='' or scope=$4 or scope='all') and $5::date between starts_on and ends_on)`,
			httpx.TenantID(ctx), fromUserID, toUserID, scope, onDate).Scan(&active)
	})
	return active, err
}

func (s *Service) ApproveJointly(ctx context.Context, refKind, refID, approverID string, required int) (int, bool, error) {
	if err := noAgent(ctx); err != nil {
		return 0, false, err
	}
	if refKind == "" || refID == "" || approverID == "" {
		return 0, false, httpx.BadRequest("ref_kind, ref_id and approver_id required")
	}
	if required <= 0 {
		required = 2
	}
	count := 0
	complete := false
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `insert into hr_joint_approvals (tenant_id, ref_kind, ref_id, approver_id)
			values ($1,$2,$3,$4::uuid) on conflict do nothing`, httpx.TenantID(ctx), refKind, refID, approverID); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `select count(*) from hr_joint_approvals where tenant_id=$1 and ref_kind=$2 and ref_id=$3`,
			httpx.TenantID(ctx), refKind, refID).Scan(&count); err != nil {
			return err
		}
		complete = count >= required
		return nil
	})
	return count, complete, err
}

func (s *Service) SetPermissionRule(ctx context.Context, role, objectType, scopeKind, scopeID string, canRead, canWrite bool) error {
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return err
	}
	if role == "" || objectType == "" || scopeKind == "" {
		return httpx.BadRequest("role, object_type and scope_kind required")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `insert into hr_permission_rules (tenant_id, role, object_type, scope_kind, scope_id, can_read, can_write)
			values ($1,$2,$3,$4,$5,$6,$7)
			on conflict (tenant_id, role, object_type, scope_kind, scope_id)
			do update set can_read=excluded.can_read, can_write=excluded.can_write`,
			httpx.TenantID(ctx), role, objectType, scopeKind, scopeID, canRead, canWrite)
		return err
	})
}

// PermissionAllows checks a role's read access to an object. For a
// department scope it walks up the current hierarchy, so a rule on a
// parent department also covers its subunits and stops covering a unit
// that is moved out.
func (s *Service) PermissionAllows(ctx context.Context, role, objectType, scopeID string) (bool, error) {
	allowed := false
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		tid := httpx.TenantID(ctx)
		var all bool
		if err := tx.QueryRow(ctx, `select exists(select 1 from hr_permission_rules where tenant_id=$1 and role=$2 and object_type=$3 and scope_kind='all' and can_read)`,
			tid, role, objectType).Scan(&all); err != nil {
			return err
		}
		if all {
			allowed = true
			return nil
		}
		cur := scopeID
		for i := 0; i < 50 && cur != ""; i++ {
			var ok bool
			if err := tx.QueryRow(ctx, `select exists(select 1 from hr_permission_rules where tenant_id=$1 and role=$2 and object_type=$3 and scope_kind='department' and scope_id=$4 and can_read)`,
				tid, role, objectType, cur).Scan(&ok); err != nil {
				return err
			}
			if ok {
				allowed = true
				return nil
			}
			var parent string
			if err := tx.QueryRow(ctx, `select coalesce(parent_id::text,'') from departments where tenant_id=$1 and id=$2::uuid`, tid, cur).Scan(&parent); err != nil {
				return nil
			}
			cur = parent
		}
		return nil
	})
	return allowed, err
}

// ---------- bulk operations ----------

func (s *Service) BulkCreateDepartments(ctx context.Context, rows []map[string]string, idempotencyKey string) (HRImportResult, error) {
	return s.ImportHR(ctx, "departments", "", idempotencyKey, rows, false)
}

func (s *Service) BulkUpdateDepartments(ctx context.Context, ids []string, prefix, suffix string) (int, error) {
	if err := noAgent(ctx); err != nil {
		return 0, err
	}
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return 0, err
	}
	if len(ids) == 0 {
		return 0, httpx.BadRequest("ids required")
	}
	n := 0
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		tid := httpx.TenantID(ctx)
		for _, id := range ids {
			tag, err := tx.Exec(ctx, `update departments set name=$3 || name || $4, version=version+1 where tenant_id=$1 and id=$2::uuid`,
				tid, id, prefix, suffix)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				return httpx.NotFound("department not found: " + id)
			}
			n++
			if err := s.WriteHistory(ctx, tx, "department", id, "bulk_rename", map[string]any{"prefix": prefix, "suffix": suffix}); err != nil {
				return err
			}
		}
		return audit.Write(ctx, tx, tid, "hr.bulk.rename_departments", "department", "", nil, map[string]any{"count": n})
	})
	if err != nil {
		return 0, err
	}
	return n, nil
}

func (s *Service) BulkTransferEmployees(ctx context.Context, ids []string, departmentID, effectiveFrom string) (int, error) {
	if err := noAgent(ctx); err != nil {
		return 0, err
	}
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return 0, err
	}
	if len(ids) == 0 || departmentID == "" {
		return 0, httpx.BadRequest("ids and department_id required")
	}
	if effectiveFrom == "" {
		effectiveFrom = time.Now().UTC().Format("2006-01-02")
	}
	if !validDate(effectiveFrom) {
		return 0, httpx.BadRequest("effective_from must be YYYY-MM-DD")
	}
	n := 0
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		tid := httpx.TenantID(ctx)
		var deptExists bool
		if err := tx.QueryRow(ctx, `select exists(select 1 from departments where tenant_id=$1 and id=$2::uuid)`, tid, departmentID).Scan(&deptExists); err != nil {
			return err
		}
		if !deptExists {
			return httpx.NotFound("department not found")
		}
		for _, id := range ids {
			var entity string
			if err := tx.QueryRow(ctx, `select coalesce(department_id::text,''), coalesce(legal_entity_id::text,'') from employees where tenant_id=$1 and id=$2::uuid`, tid, id).Scan(new(string), &entity); err != nil {
				return httpx.NotFound("employee not found: " + id)
			}
			if _, err := tx.Exec(ctx, `insert into employee_assignments (tenant_id, employee_id, department_id, entity_id, effective_from)
				values ($1,$2::uuid,$3::uuid,nullif($4,'')::uuid,$5::date)`, tid, id, departmentID, entity, effectiveFrom); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `update employees set department_id=$3::uuid where tenant_id=$1 and id=$2::uuid`, tid, id, departmentID); err != nil {
				return err
			}
			n++
			if err := s.WriteHistory(ctx, tx, "employee", id, "bulk_transfer", map[string]any{"department_id": departmentID}); err != nil {
				return err
			}
		}
		return audit.Write(ctx, tx, tid, "hr.bulk.transfer", "employee", "", nil, map[string]any{"count": n, "department_id": departmentID})
	})
	if err != nil {
		return 0, err
	}
	return n, nil
}

func (s *Service) BulkTerminateEmployees(ctx context.Context, ids []string, endDate, reason string) (int, error) {
	if err := noAgent(ctx); err != nil {
		return 0, err
	}
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return 0, err
	}
	if len(ids) == 0 {
		return 0, httpx.BadRequest("ids required")
	}
	if endDate == "" {
		endDate = time.Now().UTC().Format("2006-01-02")
	}
	if !validDate(endDate) {
		return 0, httpx.BadRequest("end_date must be YYYY-MM-DD")
	}
	n := 0
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		tid := httpx.TenantID(ctx)
		for _, id := range ids {
			tag, err := tx.Exec(ctx, `update employees set status='terminated', end_date=$3::date where tenant_id=$1 and id=$2::uuid`,
				tid, id, endDate)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				return httpx.NotFound("employee not found: " + id)
			}
			n++
			if err := s.WriteHistory(ctx, tx, "employee", id, "bulk_terminate", map[string]any{"end_date": endDate, "reason": reason}); err != nil {
				return err
			}
		}
		return audit.Write(ctx, tx, tid, "hr.bulk.terminate", "employee", "", nil, map[string]any{"count": n, "end_date": endDate})
	})
	if err != nil {
		return 0, err
	}
	return n, nil
}

// ---------- translation ----------

func (s *Service) SetTranslation(ctx context.Context, entityType, entityID, locale, field, value string) error {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return err
	}
	if entityType == "" || entityID == "" || locale == "" {
		return httpx.BadRequest("entity_type, entity_id and locale required")
	}
	if field == "" {
		field = "name"
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `insert into hr_translations (tenant_id, entity_type, entity_id, locale, field, value)
			values ($1,$2,$3,$4,$5,$6)
			on conflict (tenant_id, entity_type, entity_id, locale, field) do update set value=excluded.value`,
			httpx.TenantID(ctx), entityType, entityID, locale, field, value)
		return err
	})
}

func (s *Service) GetTranslation(ctx context.Context, entityType, entityID, locale, field string) (string, error) {
	if field == "" {
		field = "name"
	}
	val := ""
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		qerr := tx.QueryRow(ctx, `select value from hr_translations where tenant_id=$1 and entity_type=$2 and entity_id=$3 and locale=$4 and field=$5`,
			httpx.TenantID(ctx), entityType, entityID, locale, field).Scan(&val)
		if qerr != nil {
			val = ""
		}
		return nil
	})
	return val, err
}

func (s *Service) SearchDepartmentsLocalized(ctx context.Context, locale, q string) ([]map[string]any, error) {
	all, err := s.rows(ctx, `select d.id::text, d.name, coalesce(d.code,'') as code,
		coalesce(t.value,'') as translated_name
		from departments d
		left join hr_translations t on t.tenant_id=d.tenant_id and t.entity_type='department' and t.entity_id=d.id::text and t.locale=$2 and t.field='name'
		where d.tenant_id=$1 order by d.name limit 2000`, httpx.TenantID(ctx), locale)
	if err != nil {
		return nil, err
	}
	needle := strings.ToLower(q)
	out := []map[string]any{}
	for _, row := range all {
		name := strings.ToLower(fmt.Sprint(row["name"]))
		tr := strings.ToLower(fmt.Sprint(row["translated_name"]))
		if strings.Contains(name, needle) || strings.Contains(tr, needle) {
			out = append(out, row)
		}
	}
	return out, nil
}

// ---------- simulation ----------

func (s *Service) SimulateOrganization(ctx context.Context, name, kind string, params map[string]any) (map[string]any, error) {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return nil, err
	}
	if kind == "" {
		kind = "merge"
	}
	result := map[string]any{"kind": kind, "applied": false}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		tid := httpx.TenantID(ctx)
		var before int
		if err := tx.QueryRow(ctx, `select count(*) from employees where tenant_id=$1`, tid).Scan(&before); err != nil {
			return err
		}
		affected := 0
		switch kind {
		case "merge", "split", "spin_off":
			src, _ := params["source_entity_id"].(string)
			dept, _ := params["source_dept_id"].(string)
			if dept != "" {
				_ = tx.QueryRow(ctx, `select count(*) from employees where tenant_id=$1 and department_id=$2::uuid`, tid, dept).Scan(&affected)
			} else if src != "" {
				_ = tx.QueryRow(ctx, `select count(*) from employees where tenant_id=$1 and legal_entity_id=$2::uuid`, tid, src).Scan(&affected)
			}
		default:
			affected = before
		}
		result["headcount_before"] = before
		result["headcount_affected"] = affected
		result["headcount_after"] = before
		result["cost_delta_cents"] = 0
		rawP, _ := json.Marshal(params)
		rawR, _ := json.Marshal(result)
		var id string
		if err := tx.QueryRow(ctx, `insert into hr_simulations (tenant_id, name, kind, params, result, created_by)
			values ($1,$2,$3,$4::jsonb,$5::jsonb,nullif($6,'')::uuid) returning id::text`,
			tid, name, kind, string(rawP), string(rawR), httpx.UserID(ctx)).Scan(&id); err != nil {
			return err
		}
		result["id"] = id
		return nil
	})
	return result, err
}

// ---------- retention, legal holds, consent, data subject requests ----------

func (s *Service) SetRetentionPolicy(ctx context.Context, objectType string, months int, basis string) error {
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return err
	}
	if objectType == "" || months < 0 {
		return httpx.BadRequest("object_type and non-negative retention_months required")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `insert into hr_retention_policies (tenant_id, object_type, retention_months, basis) values ($1,$2,$3,$4)`,
			httpx.TenantID(ctx), objectType, months, basis)
		return err
	})
}

func (s *Service) PlaceLegalHold(ctx context.Context, objectType, objectID, reason string) (string, error) {
	if err := noAgent(ctx); err != nil {
		return "", err
	}
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return "", err
	}
	if objectType == "" || objectID == "" || strings.TrimSpace(reason) == "" {
		return "", httpx.BadRequest("object_type, object_id and reason required")
	}
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		tid := httpx.TenantID(ctx)
		if err := tx.QueryRow(ctx, `insert into hr_legal_holds (tenant_id, object_type, object_id, reason, placed_by)
			values ($1,$2,$3,$4,nullif($5,'')::uuid) returning id::text`,
			tid, objectType, objectID, reason, httpx.UserID(ctx)).Scan(&id); err != nil {
			return err
		}
		if objectType == "employee" {
			_, _ = tx.Exec(ctx, `update employees set legal_hold=true where tenant_id=$1 and id=$2::uuid`, tid, objectID)
		}
		return audit.Write(ctx, tx, tid, "hr.legal_hold.place", objectType, objectID, nil, map[string]any{"hold_id": id, "reason": reason})
	})
	return id, err
}

func (s *Service) ReleaseLegalHold(ctx context.Context, holdID string) error {
	if err := noAgent(ctx); err != nil {
		return err
	}
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return err
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tid := httpx.TenantID(ctx)
		var objectType, objectID string
		if err := tx.QueryRow(ctx, `select object_type, object_id from hr_legal_holds where tenant_id=$1 and id=$2 and status='active' for update`,
			tid, holdID).Scan(&objectType, &objectID); err != nil {
			return httpx.NotFound("active legal hold not found")
		}
		if _, err := tx.Exec(ctx, `update hr_legal_holds set status='released', released_at=now() where tenant_id=$1 and id=$2`, tid, holdID); err != nil {
			return err
		}
		if objectType == "employee" {
			var stillHeld bool
			_ = tx.QueryRow(ctx, `select exists(select 1 from hr_legal_holds where tenant_id=$1 and object_type='employee' and object_id=$2 and status='active')`,
				tid, objectID).Scan(&stillHeld)
			if !stillHeld {
				_, _ = tx.Exec(ctx, `update employees set legal_hold=false where tenant_id=$1 and id=$2::uuid`, tid, objectID)
			}
		}
		return audit.Write(ctx, tx, tid, "hr.legal_hold.release", objectType, objectID, nil, map[string]any{"hold_id": holdID})
	})
}

func (s *Service) LegalHoldActive(ctx context.Context, objectType, objectID string) (bool, error) {
	active := false
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `select exists(select 1 from hr_legal_holds where tenant_id=$1 and object_type=$2 and object_id=$3 and status='active')`,
			httpx.TenantID(ctx), objectType, objectID).Scan(&active)
	})
	return active, err
}

// DeleteDepartmentProtected refuses to delete a department that is under a
// legal hold or still has employees or history.
func (s *Service) DeleteDepartmentProtected(ctx context.Context, deptID string) error {
	if err := noAgent(ctx); err != nil {
		return err
	}
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return err
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tid := httpx.TenantID(ctx)
		var exists bool
		if err := tx.QueryRow(ctx, `select exists(select 1 from departments where tenant_id=$1 and id=$2::uuid)`, tid, deptID).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return httpx.NotFound("department not found")
		}
		var held bool
		if err := tx.QueryRow(ctx, `select exists(select 1 from hr_legal_holds where tenant_id=$1 and object_type in ('department','employee') and status='active'
			and (object_id=$2 or (object_type='employee' and exists(select 1 from employees e where e.tenant_id=$1 and e.id::text=hr_legal_holds.object_id and e.department_id=$2::uuid))))`,
			tid, deptID).Scan(&held); err != nil {
			return err
		}
		if held {
			return httpx.Conflict("a legal hold prevents deletion of this department")
		}
		var refs int
		if err := tx.QueryRow(ctx, `select (select count(*) from employees where tenant_id=$1 and department_id=$2::uuid)
			+ (select count(*) from employee_assignments where tenant_id=$1 and department_id=$2::uuid)
			+ (select count(*) from departments where tenant_id=$1 and parent_id=$2::uuid)`, tid, deptID).Scan(&refs); err != nil {
			return err
		}
		if refs > 0 {
			return httpx.Conflict("department has dependent records or history and cannot be erased")
		}
		if _, err := tx.Exec(ctx, `delete from departments where tenant_id=$1 and id=$2::uuid`, tid, deptID); err != nil {
			return err
		}
		return audit.Write(ctx, tx, tid, "hr.department.delete", "department", deptID, nil, nil)
	})
}

func (s *Service) RecordConsent(ctx context.Context, subjectType, subjectID, purpose string, granted bool, evidence string) (string, error) {
	if subjectType == "" || subjectID == "" || purpose == "" {
		return "", httpx.BadRequest("subject_type, subject_id and purpose required")
	}
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		tid := httpx.TenantID(ctx)
		status := "withdrawn"
		if granted {
			status = "granted"
		}
		if err := tx.QueryRow(ctx, `insert into hr_consent_records (tenant_id, subject_type, subject_id, purpose, granted, granted_at, withdrawn_at, evidence)
			values ($1,$2,$3,$4,$5,case when $5 then now() else null end,case when $5 then null else now() end,$6) returning id::text`,
			tid, subjectType, subjectID, purpose, granted, evidence).Scan(&id); err != nil {
			return err
		}
		if subjectType == "employee" {
			_, _ = tx.Exec(ctx, `update employees set consent_status=$3 where tenant_id=$1 and id=$2::uuid`, tid, subjectID, status)
		}
		return audit.Write(ctx, tx, tid, "hr.consent.record", subjectType, subjectID, nil, map[string]any{"purpose": purpose, "granted": granted})
	})
	return id, err
}

func (s *Service) RequestDataSubject(ctx context.Context, subjectType, subjectID, kind, detail string) (string, error) {
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return "", err
	}
	if subjectType == "" || subjectID == "" {
		return "", httpx.BadRequest("subject_type and subject_id required")
	}
	if kind == "" {
		kind = "access"
	}
	switch kind {
	case "access", "erasure", "portability", "rectification", "restriction":
	default:
		return "", httpx.BadRequest("kind must be access, erasure, portability, rectification or restriction")
	}
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `insert into hr_data_subject_requests (tenant_id, subject_type, subject_id, kind, status, detail, requested_by)
			values ($1,$2,$3,$4,'open',$5,nullif($6,'')::uuid) returning id::text`,
			httpx.TenantID(ctx), subjectType, subjectID, kind, detail, httpx.UserID(ctx)).Scan(&id); err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "hr.dsr.open", subjectType, subjectID, nil, map[string]any{"kind": kind})
	})
	return id, err
}

func (s *Service) CompleteDataSubjectRequest(ctx context.Context, id, response string) error {
	if err := noAgent(ctx); err != nil {
		return err
	}
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return err
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tid := httpx.TenantID(ctx)
		var subjectType, subjectID, kind, status string
		if err := tx.QueryRow(ctx, `select subject_type, subject_id, kind, status from hr_data_subject_requests where tenant_id=$1 and id=$2 for update`,
			tid, id).Scan(&subjectType, &subjectID, &kind, &status); err != nil {
			return httpx.NotFound("request not found")
		}
		if status != "open" {
			return httpx.Conflict("request already completed")
		}
		if subjectType == "employee" {
			var held bool
			_ = tx.QueryRow(ctx, `select exists(select 1 from hr_legal_holds where tenant_id=$1 and object_type='employee' and object_id=$2 and status='active')`,
				tid, subjectID).Scan(&held)
			if held && (kind == "erasure" || kind == "restriction") {
				return httpx.Conflict("a legal hold prevents erasure or restriction of this record")
			}
		}
		payload := map[string]any{"note": response}
		if kind == "access" || kind == "portability" {
			rows, err := tx.Query(ctx, `select id::text, first_name, last_name, coalesce(email,''), coalesce(phone,''), coalesce(job_title,''), status, start_date::text,
				coalesce(employee_number,''), coalesce(location,''), data_classification, consent_status, legal_hold
				from employees where tenant_id=$1 and id=$2::uuid`, tid, subjectID)
			if err == nil {
				records := []map[string]any{}
				fds := rows.FieldDescriptions()
				for rows.Next() {
					vals, err := rows.Values()
					if err != nil {
						break
					}
					m := map[string]any{}
					for i, fd := range fds {
						m[fd.Name] = vals[i]
					}
					records = append(records, m)
				}
				rows.Close()
				payload["records"] = records
			}
		}
		raw, _ := json.Marshal(payload)
		if _, err := tx.Exec(ctx, `update hr_data_subject_requests set status='completed', response=$3::jsonb, completed_at=now() where tenant_id=$1 and id=$2`,
			tid, id, string(raw)); err != nil {
			return err
		}
		if kind == "erasure" && subjectType == "employee" {
			_, _ = tx.Exec(ctx, `update employees set status='terminated', end_date=coalesce(end_date,current_date), email=null, phone=null, location='' where tenant_id=$1 and id=$2::uuid`, tid, subjectID)
		}
		return audit.Write(ctx, tx, tid, "hr.dsr.complete", subjectType, subjectID, nil, map[string]any{"kind": kind})
	})
}

// ---------- locked periods and time zones ----------

func (s *Service) LockHRPeriod(ctx context.Context, start, end, reason string) error {
	if err := httpx.RequireRole(ctx, "admin"); err != nil {
		return err
	}
	if start == "" || end == "" || !validDate(start) || !validDate(end) {
		return httpx.BadRequest("period_start and period_end must be YYYY-MM-DD")
	}
	if end < start {
		return httpx.BadRequest("period_end cannot be before period_start")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `insert into hr_locked_periods (tenant_id, period_start, period_end, reason, locked_by)
			values ($1,$2::date,$3::date,$4,nullif($5,'')::uuid)`, httpx.TenantID(ctx), start, end, reason, httpx.UserID(ctx))
		if err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "hr.period.lock", "hr_period", start, nil, map[string]any{"end": end, "reason": reason})
	})
}

func (s *Service) EffectiveDateForTimezone(ctx context.Context, tz string, at time.Time) (string, error) {
	if tz == "" {
		_ = s.tenant(ctx, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `select timezone from tenants where id=$1`, httpx.TenantID(ctx)).Scan(&tz)
		})
	}
	if tz == "" {
		tz = "UTC"
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return "", httpx.BadRequest("unknown timezone: " + tz)
	}
	return at.In(loc).Format("2006-01-02"), nil
}

// ---------- deterministic analytics ----------

// PredictAttritionRisk returns an advisory score from real HR rows. It is a
// transparent screen, not a decision.
func (s *Service) PredictAttritionRisk(ctx context.Context, employeeID string) (map[string]any, error) {
	if employeeID == "" {
		return nil, httpx.BadRequest("employee_id required")
	}
	out := map[string]any{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		tid := httpx.TenantID(ctx)
		var start, status string
		if err := tx.QueryRow(ctx, `select coalesce(start_date::text,''), status from employees where tenant_id=$1 and id=$2::uuid`, tid, employeeID).Scan(&start, &status); err != nil {
			return httpx.NotFound("employee not found")
		}
		score := 15
		factors := []string{"deterministic screen: tenure, status and latest rating"}
		if status == "on_leave" {
			score += 15
			factors = append(factors, "on leave")
		}
		if status == "terminated" {
			score = 100
			factors = append(factors, "terminated")
		}
		if start != "" {
			if t, err := time.Parse("2006-01-02", start); err == nil {
				years := time.Since(t).Hours() / 24 / 365
				if years < 1 {
					score += 20
					factors = append(factors, "under one year tenure")
				}
			}
		}
		var rating int
		qerr := tx.QueryRow(ctx, `select coalesce(max(rating),0) from performance_reviews where tenant_id=$1 and employee_id=$2::uuid`, tid, employeeID).Scan(&rating)
		if qerr == nil {
			if rating > 0 && rating <= 2 {
				score += 25
				factors = append(factors, "low latest rating")
			} else if rating >= 4 {
				score -= 5
				factors = append(factors, "strong rating")
			}
		}
		if score < 0 {
			score = 0
		}
		if score > 100 {
			score = 100
		}
		label := "low"
		if score >= 60 {
			label = "high"
		} else if score >= 35 {
			label = "medium"
		}
		out = map[string]any{"employee_id": employeeID, "score": score, "risk": label, "factors": factors, "advisory": true}
		return nil
	})
	return out, err
}

// AnalyzeSentiment classifies free text with a fixed word list. It is an
// advisory screening signal for a human reviewer, never a finding.
func (s *Service) AnalyzeSentiment(ctx context.Context, text string) (map[string]any, error) {
	if strings.TrimSpace(text) == "" {
		return nil, httpx.BadRequest("text required")
	}
	pos := []string{"good", "great", "excellent", "happy", "supportive", "helpful", "kind", "fair", "respect"}
	neg := []string{"bad", "poor", "hostile", "angry", "unfair", "harass", "discriminat", "threat", "bully"}
	low := strings.ToLower(text)
	p, n := 0, 0
	for _, w := range pos {
		if strings.Contains(low, w) {
			p++
		}
	}
	for _, w := range neg {
		if strings.Contains(low, w) {
			n++
		}
	}
	label := "neutral"
	if p > n {
		label = "positive"
	} else if n > p {
		label = "negative"
	}
	return map[string]any{"sentiment": label, "positive_terms": p, "negative_terms": n, "advisory": true}, nil
}

func (s *Service) CloseHRAlert(ctx context.Context, id, resolution string) error {
	if err := noAgent(ctx); err != nil {
		return err
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `update hr_alerts set status='resolved', resolution=$3, resolved_at=now() where tenant_id=$1 and id=$2 and status='open'`,
			httpx.TenantID(ctx), id, resolution)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.Conflict("alert not found or already closed")
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "hr.alert.close", "hr_alert", id, nil, map[string]any{"resolution": resolution})
	})
}

// FindDuplicateEmployees returns likely matches without merging anything.
func (s *Service) FindDuplicateEmployees(ctx context.Context, email, phone, employeeNumber, nationalID string) ([]string, error) {
	ids := []string{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `select id::text from employees where tenant_id=$1 and (
			(nullif($2,'') is not null and lower(coalesce(email,''))=lower($2)) or
			(nullif($3,'') is not null and coalesce(phone,'')=$3) or
			(nullif($4,'') is not null and lower(coalesce(employee_number,''))=lower($4)) or
			(nullif($5,'') is not null and lower(coalesce(national_id,''))=lower($5)))
			order by created_at`, httpx.TenantID(ctx), email, phone, employeeNumber, nationalID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				return err
			}
			ids = append(ids, id)
		}
		return rows.Err()
	})
	return ids, err
}

// MergeEmployees keeps both rows (the duplicate becomes a tombstone with
// merged_into set) and moves the history rows to the primary record.
func (s *Service) MergeEmployees(ctx context.Context, primaryID, duplicateID string) error {
	if err := noAgent(ctx); err != nil {
		return err
	}
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return err
	}
	if primaryID == "" || duplicateID == "" || primaryID == duplicateID {
		return httpx.BadRequest("primary and duplicate employee must differ")
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tid := httpx.TenantID(ctx)
		var mergedTo string
		if err := tx.QueryRow(ctx, `select coalesce(merged_into::text,'') from employees where tenant_id=$1 and id=$2::uuid for update`, tid, primaryID).Scan(&mergedTo); err != nil {
			return httpx.NotFound("primary employee not found")
		}
		if mergedTo != "" {
			return httpx.Conflict("primary employee is already merged into another record")
		}
		if err := tx.QueryRow(ctx, `select coalesce(merged_into::text,'') from employees where tenant_id=$1 and id=$2::uuid for update`, tid, duplicateID).Scan(&mergedTo); err != nil {
			return httpx.NotFound("duplicate employee not found")
		}
		if mergedTo != "" {
			return httpx.Conflict("duplicate employee is already merged")
		}
		moved := 0
		for _, tbl := range []string{"employee_assignments", "contracts", "employee_role_history", "employee_status_history",
			"employee_skills", "employee_documents", "hr_cases", "employee_goals", "course_enrolments", "leave_requests", "employment_terms"} {
			tag, err := tx.Exec(ctx, `update `+tbl+` set employee_id=$3::uuid where tenant_id=$1 and employee_id=$2::uuid`, tid, duplicateID, primaryID)
			if err != nil {
				return err
			}
			moved += int(tag.RowsAffected())
		}
		if _, err := tx.Exec(ctx, `update employees set merged_into=$3::uuid, merged_at=now(), status='terminated', end_date=coalesce(end_date,current_date), possible_duplicate=true
			where tenant_id=$1 and id=$2::uuid`, tid, duplicateID, primaryID); err != nil {
			return err
		}
		if err := s.WriteHistory(ctx, tx, "employee", primaryID, "merge", map[string]any{"duplicate_id": duplicateID, "moved_rows": moved}); err != nil {
			return err
		}
		return audit.Write(ctx, tx, tid, "hr.employee.merge", "employee", primaryID, nil, map[string]any{"duplicate_id": duplicateID, "moved_rows": moved})
	})
}

// ---------- agent proposal runtime ----------

func (s *Service) CreateAgentProposal(ctx context.Context, kind, title string, detail map[string]any) (string, error) {
	switch kind {
	case "create_department", "create_entity", "change_employee", "restructure":
	default:
		return "", httpx.BadRequest("kind must be create_department, create_entity, change_employee or restructure")
	}
	if strings.TrimSpace(title) == "" {
		return "", httpx.BadRequest("title required")
	}
	if httpx.TenantID(ctx) == "" {
		return "", httpx.BadRequest("tenant required")
	}
	raw, _ := json.Marshal(detail)
	empID := ""
	if v, ok := detail["employee_id"].(string); ok {
		empID = v
	}
	var id string
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `insert into agent_proposals (tenant_id, employee_id, kind, title, status, detail)
			values ($1,nullif($2,'')::uuid,$3,$4,'pending',$5::jsonb) returning id::text`,
			httpx.TenantID(ctx), empID, kind, title, string(raw)).Scan(&id); err != nil {
			return err
		}
		return audit.Write(ctx, tx, httpx.TenantID(ctx), "hr.agent.propose", "agent_proposal", id, nil,
			map[string]any{"kind": kind, "title": title, "actor_type": httpx.ActorType(ctx)})
	})
	return id, err
}

func (s *Service) ListAgentProposals(ctx context.Context) ([]map[string]any, error) {
	return s.rows(ctx, `select id, kind, title, status, detail, coalesce(decided_by::text,'') as decided_by,
		coalesce(decision_note,'') as decision_note, applied_id, created_at::text, coalesce(decided_at::text,'') as decided_at
		from agent_proposals where tenant_id=$1 order by created_at desc limit 200`, httpx.TenantID(ctx))
}

func (s *Service) DecideAgentProposal(ctx context.Context, id string, approve bool, note string) error {
	if err := noAgent(ctx); err != nil {
		return err
	}
	if err := httpx.RequireRole(ctx, "manager"); err != nil {
		return err
	}
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tid := httpx.TenantID(ctx)
		var kind, title, status string
		var raw []byte
		if err := tx.QueryRow(ctx, `select kind, coalesce(title,''), status, detail from agent_proposals where tenant_id=$1 and id=$2 for update`,
			tid, id).Scan(&kind, &title, &status, &raw); err != nil {
			return httpx.NotFound("proposal not found")
		}
		if status != "pending" {
			return httpx.Conflict("proposal already decided")
		}
		var detail map[string]any
		_ = json.Unmarshal(raw, &detail)
		next := "rejected"
		applied := ""
		if approve {
			switch kind {
			case "create_department":
				name, _ := detail["name"].(string)
				code, _ := detail["code"].(string)
				name = strings.TrimSpace(name)
				code = strings.ToUpper(strings.TrimSpace(code))
				if name == "" || code == "" {
					return httpx.BadRequest("proposal detail needs name and code")
				}
				if err := tx.QueryRow(ctx, `insert into departments (tenant_id, name, code) values ($1,$2,$3)
					on conflict (tenant_id, code) do update set name=excluded.name returning id::text`, tid, name, code).Scan(&applied); err != nil {
					return err
				}
			case "create_entity":
				name, _ := detail["name"].(string)
				code, _ := detail["code"].(string)
				name = strings.TrimSpace(name)
				code = strings.ToUpper(strings.TrimSpace(code))
				if name == "" || code == "" {
					return httpx.BadRequest("proposal detail needs name and code")
				}
				country := "GM"
				currency := "GMD"
				_ = tx.QueryRow(ctx, `select country, currency from tenants where id=$1`, tid).Scan(&country, &currency)
				if err := tx.QueryRow(ctx, `insert into legal_entities (tenant_id, code, name, country, currency) values ($1,$2,$3,$4,$5)
					on conflict (tenant_id, code) do update set name=excluded.name returning id::text`, tid, code, name, country, currency).Scan(&applied); err != nil {
					return err
				}
			case "change_employee":
				empID, _ := detail["employee_id"].(string)
				field, _ := detail["field"].(string)
				value, _ := detail["value"].(string)
				col := ""
				switch field {
				case "job_title":
					col = "job_title"
				case "location":
					col = "location"
				case "phone":
					col = "phone"
				case "department_id":
					col = "department_id"
				case "manager_id":
					col = "manager_id"
				case "position_id":
					col = "position_id"
				case "legal_entity_id":
					col = "legal_entity_id"
				default:
					return httpx.BadRequest("field not allowed in an employee proposal")
				}
				q := `update employees set ` + col + `=$3 where tenant_id=$1 and id=$2::uuid`
				if strings.HasSuffix(col, "_id") {
					q = `update employees set ` + col + `=nullif($3,'')::uuid where tenant_id=$1 and id=$2::uuid`
				}
				tag, err := tx.Exec(ctx, q, tid, empID, value)
				if err != nil {
					return err
				}
				if tag.RowsAffected() == 0 {
					return httpx.NotFound("employee not found")
				}
				applied = empID
			case "restructure":
				rid := ""
				rawD, _ := json.Marshal(detail)
				if err := tx.QueryRow(ctx, `insert into hr_org_restructures (tenant_id, kind, name, status, detail)
					values ($1,'restructure',$2,'planned',$3::jsonb) returning id::text`, tid, title, string(rawD)).Scan(&rid); err != nil {
					return err
				}
				applied = rid
			}
			next = "approved"
		}
		if _, err := tx.Exec(ctx, `update agent_proposals set status=$3, decided_by=nullif($4,'')::uuid, decided_at=now(), decision_note=$5, applied_id=$6
			where tenant_id=$1 and id=$2`, tid, id, next, httpx.UserID(ctx), note, applied); err != nil {
			return err
		}
		if err := s.WriteHistory(ctx, tx, "agent_proposal", id, next, map[string]any{"applied_id": applied, "note": note}); err != nil {
			return err
		}
		return audit.Write(ctx, tx, tid, "hr.agent.decide", "agent_proposal", id, nil,
			map[string]any{"approved": approve, "applied_id": applied})
	})
}
