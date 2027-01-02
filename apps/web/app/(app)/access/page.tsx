"use client";

// Access: members, invitations, roles and permissions, ownership, and approval limits.
// Every control follows the caller's effective permissions. The server is the
// source of truth and rejects anything the caller may not do.

import { useCallback, useEffect, useMemo, useState } from "react";
import Link from "next/link";
import {
  api,
  userActionFor,
  type InvitationOut,
  type PermDef,
  type RoleOut,
} from "../../../lib/api";
import { askConfirm } from "../../../lib/dialog";
import { moneyFmt } from "../../../lib/ui";
import { amountStep, numberToMinor, minorToNumber } from "../../../lib/money";
import { IconCopy, IconPlus, IconShield, IconX } from "../../../lib/icons";

const STATUS_STYLE: Record<string, string> = {
  pending: "accent",
  active: "good",
  accepted: "good",
  suspended: "warn",
  declined: "muted",
  revoked: "bad",
  expired: "warn",
  exhausted: "muted",
  removed: "muted",
  cancelled: "muted",
};
const STATUS_LABEL: Record<string, string> = {
  pending: "Pending",
  active: "Active",
  accepted: "Accepted",
  suspended: "Suspended",
  declined: "Declined",
  revoked: "Cancelled",
  expired: "Expired",
  exhausted: "Used up",
  removed: "Removed",
  cancelled: "Cancelled",
};

function initials(name: string, email: string): string {
  const src = (name || email || "?").trim();
  const parts = src.split(/\s+/).filter(Boolean);
  if (parts.length >= 2) return (parts[0][0] + parts[1][0]).toUpperCase();
  return src.slice(0, 2).toUpperCase();
}
function dateShort(iso?: string): string {
  if (!iso) return "";
  const t = Date.parse(iso);
  if (!Number.isFinite(t)) return iso;
  return new Date(t).toLocaleDateString(undefined, {
    day: "numeric",
    month: "short",
    year: "numeric",
  });
}
function dateTimeShort(iso?: string): string {
  if (!iso) return "";
  const t = Date.parse(iso);
  if (!Number.isFinite(t)) return iso;
  return new Date(t).toLocaleString(undefined, {
    day: "numeric",
    month: "short",
    hour: "2-digit",
    minute: "2-digit",
  });
}

export default function AccessPage() {
  const [me, setMe] = useState<any>(null);
  const [roleData, setRoleData] = useState<{
    roles: RoleOut[];
    permissions: PermDef[];
    can_manage: boolean;
  }>({ roles: [], permissions: [], can_manage: false });
  const [members, setMembers] = useState<any[]>([]);
  const [invites, setInvites] = useState<InvitationOut[]>([]);
  const [transfers, setTransfers] = useState<any[]>([]);
  const [limits, setLimits] = useState({
    limit_cents: 0,
    second_approver: false,
    agent_max_cents: 0,
    has_row: false,
  });
  const [runs, setRuns] = useState<any[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [msg, setMsg] = useState("");
  const [busy, setBusy] = useState("");
  const [tab, setTab] = useState("members");

  // Invitations
  const [inviteTab, setInviteTab] = useState<"email" | "link" | "bulk">("email");
  const [inviteForm, setInviteForm] = useState({
    email: "",
    role: "employee",
    expires: "7",
    maxUses: "1",
  });
  const [bulkForm, setBulkForm] = useState({ emails: "", role: "employee", expires: "7" });
  const [bulkResult, setBulkResult] = useState<any[] | null>(null);
  const [lastInvite, setLastInvite] = useState<InvitationOut | null>(null);

  // Members
  const [roleDraft, setRoleDraft] = useState<Record<string, string>>({});
  const [overrideFor, setOverrideFor] = useState("");
  const [overrideDraft, setOverrideDraft] = useState<Record<string, "allow" | "deny" | "">>({});
  const [removeFor, setRemoveFor] = useState("");

  // Roles
  const [roleEdit, setRoleEdit] = useState("");
  const [roleName, setRoleName] = useState("");
  const [roleDesc, setRoleDesc] = useState("");
  const [rolePerms, setRolePerms] = useState<Record<string, boolean>>({});
  const [newRole, setNewRole] = useState({ name: "", description: "", base: "employee" });

  // Ownership
  const [transferTo, setTransferTo] = useState("");

  // Limits
  const [limitForm, setLimitForm] = useState({ limit: "", agentMax: "", second: false });
  const [testNote, setTestNote] = useState("");

  const can = useCallback(
    (key: string) => {
      if (!me) return false;
      if (me.role === "owner") return true;
      return Array.isArray(me.permissions) && me.permissions.includes(key);
    },
    [me],
  );

  const load = useCallback(async () => {
    setError("");
    try {
      const m = await api.me();
      setMe(m);
      const [rd, tr] = await Promise.all([
        api.orgRoles().catch(() => ({ roles: [], permissions: [], can_manage: false })),
        api.ownershipTransfers().catch(() => [] as any[]),
      ]);
      setRoleData(rd);
      setTransfers(Array.isArray(tr) ? tr : []);
      const owner = m.role === "owner";
      const has = (k: string) => owner || (m.permissions ?? []).includes(k);
      if (
        has("members.read") ||
        has("members.manage") ||
        has("roles.manage") ||
        has("members.invite")
      ) {
        const ms = await api.members().catch(() => []);
        setMembers(Array.isArray(ms) ? ms : []);
      }
      if (has("members.invite")) {
        const iv = await api.invitations().catch(() => []);
        setInvites(Array.isArray(iv) ? iv : []);
      }
      const [lim, pr] = await Promise.all([
        api.approvalLimits().catch(() => null),
        api.payRuns().catch(() => [] as any[]),
      ]);
      setRuns(Array.isArray(pr) ? pr : []);
      if (lim) {
        setLimits({
          limit_cents: Number(lim.limit_cents ?? 0),
          second_approver: Boolean(lim.second_approver),
          agent_max_cents: Number(lim.agent_max_cents ?? 0),
          has_row: Boolean(lim.has_row),
        });
        setLimitForm({
          limit: lim.limit_cents ? String(minorToNumber(lim.limit_cents)) : "",
          agentMax: lim.agent_max_cents ? String(minorToNumber(lim.agent_max_cents)) : "",
          second: Boolean(lim.second_approver),
        });
      }
    } catch (e: any) {
      setError(userActionFor(e));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  const permsByGroup = useMemo(() => {
    const out: Record<string, PermDef[]> = {};
    for (const p of roleData.permissions) (out[p.group] ??= []).push(p);
    return out;
  }, [roleData.permissions]);

  const activeMembers = members.filter((m) => m.status === "active");
  const owner = members.find((m) => m.is_owner);
  const canManageMembers = can("members.manage");
  const canManageRoles = can("roles.manage");
  const canInvite = can("members.invite");
  const canTransfer = can("ownership.transfer");
  const canViewMembers =
    can("members.read") || can("members.manage") || can("roles.manage") || can("members.invite");
  const incoming = transfers.filter((t) => t.incoming && t.status === "pending");
  const outgoing = transfers.filter((t) => t.outgoing && t.status === "pending");
  const showTabs = [
    { id: "members", label: "Members" },
    ...(canInvite ? [{ id: "invitations", label: "Invitations" }] : []),
    { id: "roles", label: "Roles & permissions" },
    ...(canTransfer || incoming.length > 0 ? [{ id: "ownership", label: "Ownership" }] : []),
    { id: "limits", label: "Approval limits" },
  ];
  const currentTab = showTabs.some((t) => t.id === tab) ? tab : (showTabs[0]?.id ?? "members");

  async function copyText(text: string) {
    try {
      await navigator.clipboard.writeText(text);
      setMsg("Link copied.");
    } catch {
      setMsg("Select the link and copy it.");
    }
  }

  // ---- invitation actions
  async function createInvite(e: React.FormEvent) {
    e.preventDefault();
    setBusy("invite");
    setError("");
    setMsg("");
    setLastInvite(null);
    try {
      const days = Math.max(1, Math.min(90, Number(inviteForm.expires) || 7));
      const out =
        inviteTab === "link"
          ? await api.createInvitation({
              role: inviteForm.role,
              kind: "link",
              expires_in_days: days,
              max_uses: Math.max(1, Math.min(1000, Number(inviteForm.maxUses) || 1)),
            })
          : await api.createInvitation({
              email: inviteForm.email.trim(),
              role: inviteForm.role,
              kind: "email",
              expires_in_days: days,
            });
      setLastInvite(out);
      setInviteForm({ ...inviteForm, email: "" });
      setMsg(
        inviteTab === "link"
          ? "Invitation link created."
          : "Invitation created. Xeem sends the email when email delivery is configured.",
      );
      const iv = await api.invitations().catch(() => []);
      setInvites(Array.isArray(iv) ? iv : []);
    } catch (err: any) {
      setError(userActionFor(err));
    } finally {
      setBusy("");
    }
  }

  async function sendBulk(e: React.FormEvent) {
    e.preventDefault();
    setBusy("bulk");
    setError("");
    setMsg("");
    setBulkResult(null);
    try {
      const emails = Array.from(
        new Set(
          bulkForm.emails
            .split(/[\s,;]+/)
            .map((x) => x.trim().toLowerCase())
            .filter((x) => x.includes("@")),
        ),
      );
      if (emails.length === 0) {
        setError("Add at least one email address.");
        setBusy("");
        return;
      }
      const out = await api.bulkInvite({
        invites: emails.map((email) => ({ email, role: bulkForm.role })),
        expires_in_days: Math.max(1, Math.min(90, Number(bulkForm.expires) || 7)),
      });
      setBulkResult(out.results ?? []);
      setBulkForm({ ...bulkForm, emails: "" });
      setMsg(`${out.sent ?? emails.length} of ${out.total ?? emails.length} invitations created.`);
      const iv = await api.invitations().catch(() => []);
      setInvites(Array.isArray(iv) ? iv : []);
    } catch (err: any) {
      setError(userActionFor(err));
    } finally {
      setBusy("");
    }
  }

  async function resendInvite(id: string) {
    setBusy("resend:" + id);
    setError("");
    setMsg("");
    try {
      const out = await api.resendInvitation(id);
      setLastInvite(out);
      setMsg("A new link was made. The old link no longer works.");
      const iv = await api.invitations().catch(() => []);
      setInvites(Array.isArray(iv) ? iv : []);
    } catch (err: any) {
      setError(userActionFor(err));
    } finally {
      setBusy("");
    }
  }

  async function revokeInvite(id: string) {
    const ok = await askConfirm({
      title: "Cancel this invitation?",
      text: "Its link stops working. Nobody can join with it after this.",
      confirmLabel: "Cancel invitation",
      danger: true,
    });
    if (!ok) return;
    setBusy("revoke:" + id);
    setError("");
    setMsg("");
    try {
      await api.revokeInvitation(id);
      setMsg("Invitation cancelled.");
      const iv = await api.invitations().catch(() => []);
      setInvites(Array.isArray(iv) ? iv : []);
    } catch (err: any) {
      setError(userActionFor(err));
    } finally {
      setBusy("");
    }
  }

  // ---- member actions
  async function changeRole(m: any, nextRole: string) {
    setBusy("role:" + m.user_id);
    setError("");
    setMsg("");
    try {
      await api.updateMember(m.user_id, { role: nextRole });
      setMsg(
        `${m.name || m.email} is now ${roleData.roles.find((r) => r.key === nextRole)?.name ?? nextRole}.`,
      );
      setRoleDraft({});
      const ms = await api.members().catch(() => []);
      setMembers(Array.isArray(ms) ? ms : []);
    } catch (err: any) {
      setError(userActionFor(err));
    } finally {
      setBusy("");
    }
  }

  async function memberAction(m: any, action: "suspend" | "restore" | "remove") {
    setBusy(action + ":" + m.user_id);
    setError("");
    setMsg("");
    try {
      if (action === "suspend") await api.suspendMember(m.user_id);
      else if (action === "restore") await api.restoreMember(m.user_id);
      else await api.removeMember(m.user_id);
      setRemoveFor("");
      setMsg(
        action === "suspend"
          ? `${m.name || m.email} is suspended and cannot enter this organization.`
          : action === "restore"
            ? `${m.name || m.email} is active again.`
            : `${m.name || m.email} was removed from this organization.`,
      );
      const ms = await api.members().catch(() => []);
      setMembers(Array.isArray(ms) ? ms : []);
    } catch (err: any) {
      setError(userActionFor(err));
    } finally {
      setBusy("");
    }
  }

  function openOverrides(m: any) {
    if (overrideFor === m.user_id) {
      setOverrideFor("");
      return;
    }
    const draft: Record<string, "allow" | "deny" | ""> = {};
    for (const p of roleData.permissions) draft[p.key] = "";
    for (const p of m.permissions ?? []) draft[p.permission] = p.effect;
    setOverrideDraft(draft);
    setOverrideFor(m.user_id);
  }

  async function saveOverrides(m: any) {
    setBusy("overrides:" + m.user_id);
    setError("");
    setMsg("");
    try {
      const permissions = Object.entries(overrideDraft)
        .filter(([, v]) => v === "allow" || v === "deny")
        .map(([permission, effect]) => ({ permission, effect: effect as "allow" | "deny" }));
      await api.updateMember(m.user_id, { permissions });
      setMsg(`Permission overrides saved for ${m.name || m.email}.`);
      setOverrideFor("");
      const ms = await api.members().catch(() => []);
      setMembers(Array.isArray(ms) ? ms : []);
    } catch (err: any) {
      setError(userActionFor(err));
    } finally {
      setBusy("");
    }
  }

  // ---- role actions
  function editRole(role: RoleOut) {
    if (!canManageRoles) return;
    setRoleEdit(role.key);
    setRoleName(role.name);
    setRoleDesc(role.description ?? "");
    const map: Record<string, boolean> = {};
    for (const p of roleData.permissions) map[p.key] = role.permissions.includes(p.key);
    setRolePerms(map);
  }

  async function saveRole(e: React.FormEvent) {
    e.preventDefault();
    const role = roleData.roles.find((r) => r.key === roleEdit);
    if (!role) return;
    setBusy("role-save");
    setError("");
    setMsg("");
    try {
      const body: any = { description: roleDesc };
      if (!role.is_system) body.name = roleName;
      if (role.key !== "owner")
        body.permissions = Object.entries(rolePerms)
          .filter(([, v]) => v)
          .map(([k]) => k);
      const out: any = await api.updateRole(role.key, body);
      setMsg(`Role ${out?.name ?? role.name} saved.`);
      setRoleEdit("");
      const [rd, ms] = await Promise.all([
        api.orgRoles().catch(() => roleData),
        canViewMembers ? api.members().catch(() => []) : Promise.resolve(null),
      ]);
      setRoleData(rd);
      if (ms) setMembers(Array.isArray(ms) ? ms : []);
    } catch (err: any) {
      setError(userActionFor(err));
    } finally {
      setBusy("");
    }
  }

  async function createCustomRole(e: React.FormEvent) {
    e.preventDefault();
    setBusy("role-new");
    setError("");
    setMsg("");
    try {
      const out: any = await api.createRole({
        name: newRole.name.trim(),
        description: newRole.description.trim(),
        base_role: newRole.base,
      });
      setMsg(`Custom role ${out?.name ?? newRole.name} created.`);
      setNewRole({ name: "", description: "", base: "employee" });
      const rd = await api.orgRoles().catch(() => roleData);
      setRoleData(rd);
    } catch (err: any) {
      setError(userActionFor(err));
    } finally {
      setBusy("");
    }
  }

  async function deleteCustomRole(key: string) {
    const ok = await askConfirm({
      title: "Delete this custom role?",
      text: "The role must have no members. People keep their other access.",
      confirmLabel: "Delete role",
      danger: true,
    });
    if (!ok) return;
    setBusy("role-del");
    setError("");
    setMsg("");
    try {
      await api.deleteRole(key);
      setMsg("Custom role deleted.");
      if (roleEdit === key) setRoleEdit("");
      const rd = await api.orgRoles().catch(() => roleData);
      setRoleData(rd);
    } catch (err: any) {
      setError(userActionFor(err));
    } finally {
      setBusy("");
    }
  }

  // ---- ownership actions
  async function startTransfer(e: React.FormEvent) {
    e.preventDefault();
    if (!transferTo) return;
    setBusy("transfer");
    setError("");
    setMsg("");
    try {
      const target = members.find((m) => m.user_id === transferTo);
      await api.createOwnershipTransfer(transferTo);
      setMsg(
        `Transfer started. ${target?.name || target?.email} must accept it before anything changes.`,
      );
      setTransferTo("");
      const tr = await api.ownershipTransfers().catch(() => []);
      setTransfers(Array.isArray(tr) ? tr : []);
    } catch (err: any) {
      setError(userActionFor(err));
    } finally {
      setBusy("");
    }
  }

  async function acceptTransfer(id: string) {
    setBusy("transfer-accept");
    setError("");
    setMsg("");
    try {
      await api.acceptOwnershipTransfer(id);
      setMsg("Ownership accepted. You are now the owner of this organization.");
      await load();
      setTab("members");
    } catch (err: any) {
      setError(userActionFor(err));
    } finally {
      setBusy("");
    }
  }

  async function cancelTransfer(id: string) {
    const ok = await askConfirm({
      title: "Cancel this ownership transfer?",
      text: "Nothing changes. The company stays with the current owner.",
      confirmLabel: "Cancel transfer",
      danger: true,
    });
    if (!ok) return;
    setBusy("transfer-cancel");
    setError("");
    setMsg("");
    try {
      await api.cancelOwnershipTransfer(id);
      setMsg("Ownership transfer cancelled.");
      const tr = await api.ownershipTransfers().catch(() => []);
      setTransfers(Array.isArray(tr) ? tr : []);
    } catch (err: any) {
      setError(userActionFor(err));
    } finally {
      setBusy("");
    }
  }

  // ---- approval limits
  async function saveLimits(e: React.FormEvent) {
    e.preventDefault();
    setBusy("limits");
    setError("");
    setMsg("");
    setTestNote("");
    try {
      const cents = (v: string) => Math.max(0, numberToMinor(v));
      const out = await api.setApprovalLimits({
        limit_cents: cents(limitForm.limit),
        second_approver: limitForm.second,
        agent_max_cents: cents(limitForm.agentMax),
      });
      setLimits({
        limit_cents: Number(out.limit_cents ?? 0),
        second_approver: Boolean(out.second_approver),
        agent_max_cents: Number(out.agent_max_cents ?? 0),
        has_row: true,
      });
      setMsg("Approval limits saved.");
    } catch (err: any) {
      setError(userActionFor(err));
    } finally {
      setBusy("");
    }
  }

  function testLimits() {
    const cutoff = Date.now() - 90 * 86400 * 1000;
    const recent = runs.filter((r) => {
      const raw = r.pay_date ?? r.payroll_date ?? r.period_end ?? r.created_at ?? "";
      const t = Date.parse(String(raw));
      return Number.isFinite(t) && t >= cutoff;
    });
    if (recent.length === 0) {
      setTestNote("No pay runs in the last 3 months to test. No result can be shown yet.");
      return;
    }
    const totalOf = (r: any) => Number(r.total_gross_cents ?? r.gross_cents ?? r.total_cents ?? 0);
    const over = recent.filter((r) => limits.limit_cents > 0 && totalOf(r) > limits.limit_cents);
    const agentBlocked = recent.filter(
      (r) => limits.agent_max_cents > 0 && totalOf(r) > limits.agent_max_cents,
    );
    setTestNote(
      `You have ${recent.length} pay run${recent.length === 1 ? "" : "s"} in the last 3 months. ` +
        (limits.limit_cents > 0
          ? `${over.length} ${over.length === 1 ? "is" : "are"} over the approval limit${limits.second_approver ? " and would need a second approver" : ""}. `
          : "No approval limit is set. ") +
        (limits.agent_max_cents > 0
          ? `${agentBlocked.length} ${agentBlocked.length === 1 ? "is" : "are"} over the limit Xeem may prepare alone.`
          : "Xeem may prepare any pay run, but still cannot approve or post it."),
    );
  }

  const canChangeLimits =
    can("org.update") ||
    can("finance.approve") ||
    can("payroll.approve") ||
    me?.role === "owner" ||
    me?.role === "admin";

  if (loading)
    return (
      <div className="card">
        <p className="muted" style={{ margin: 0 }}>
          Loading access…
        </p>
      </div>
    );

  return (
    <div className="acc-page">
      <div className="rec-head">
        <div>
          <span className="eyebrow">People and access</span>
          <h1>Access</h1>
          <p>
            Members, invitations, roles, permissions, ownership, and approval limits. Each
            organization keeps its own list. A person keeps one Xeem account across organizations.
          </p>
        </div>
        <Link href="/organization" className="ghost btn-sm">
          Organization settings
        </Link>
      </div>

      {error && (
        <div className="error" role="alert" style={{ marginBottom: 12 }}>
          {error}
        </div>
      )}
      {msg && (
        <div className="result-banner" role="status" style={{ marginBottom: 12 }}>
          {msg}
        </div>
      )}

      <div className="acc-tabs" role="tablist" aria-label="Access sections">
        {showTabs.map((t) => (
          <button
            key={t.id}
            type="button"
            role="tab"
            aria-selected={currentTab === t.id}
            className={`acc-tab${currentTab === t.id ? " on" : ""}`}
            onClick={() => {
              setTab(t.id);
              setError("");
              setMsg("");
            }}
          >
            {t.label}
            {t.id === "members" && members.length > 0 && (
              <span className="acc-tab-count">
                {members.filter((m) => m.status !== "removed").length}
              </span>
            )}
            {t.id === "invitations" && invites.filter((i) => i.status === "pending").length > 0 && (
              <span className="acc-tab-count">
                {invites.filter((i) => i.status === "pending").length}
              </span>
            )}
            {t.id === "ownership" && incoming.length + outgoing.length > 0 && (
              <span className="acc-tab-count">{incoming.length + outgoing.length}</span>
            )}
          </button>
        ))}
      </div>

      {/* ---------------- MEMBERS ---------------- */}
      {currentTab === "members" && (
        <section className="acc-card">
          <div className="acc-card-head">
            <div>
              <h2>Members</h2>
              <p>
                {canViewMembers
                  ? `${members.filter((m) => m.status !== "removed").length} member${members.filter((m) => m.status !== "removed").length === 1 ? "" : "s"} in this organization.`
                  : "You do not have permission to view the member list."}
              </p>
            </div>
            {canInvite && (
              <button
                type="button"
                className="primary btn-sm"
                onClick={() => {
                  setTab("invitations");
                  setInviteTab("email");
                  setLastInvite(null);
                }}
              >
                <IconPlus width={14} height={14} /> Invite people
              </button>
            )}
          </div>

          {canInvite && incoming.length > 0 && (
            <div className="acc-callout">
              <b>Ownership transfer waiting for you.</b>
              <span>
                {incoming[0].from_name || incoming[0].from_email} wants to make you the owner. Open
                the Ownership tab to accept.
              </span>
              <button type="button" className="ghost btn-sm" onClick={() => setTab("ownership")}>
                Open Ownership
              </button>
            </div>
          )}

          {!canViewMembers ? (
            <div className="acc-empty">
              Only a member with “View members” can see the member list. Your role is{" "}
              {me?.role || "member"}.
            </div>
          ) : members.length === 0 ? (
            <div className="acc-empty">No members yet.</div>
          ) : (
            <div className="acc-members">
              {members.map((m) => {
                const isSelf = m.user_id === me?.user_id;
                const locked = m.is_owner || isSelf || !canManageMembers;
                const draftRole = roleDraft[m.user_id] ?? m.role;
                const removed = m.status === "removed";
                const overrideCount = (m.permissions ?? []).length;
                return (
                  <div key={m.user_id} className={`acc-member-wrap${removed ? " is-removed" : ""}`}>
                    <div className="acc-member">
                      <span className="acc-ava">{initials(m.name || "", m.email || "")}</span>
                      <span className="acc-member-main">
                        <span className="acc-member-name">
                          {m.name || m.email || "Person"}
                          {isSelf ? " (you)" : ""}
                        </span>
                        <span className="acc-member-email">
                          {m.email}
                          {m.employee_id ? " · linked to an employee record" : ""}
                          {overrideCount > 0
                            ? ` · ${overrideCount} override${overrideCount === 1 ? "" : "s"}`
                            : ""}
                        </span>
                      </span>
                      <span className="acc-member-tags">
                        <span className={`badge ${STATUS_STYLE[m.status] ?? "muted"}`}>
                          {STATUS_LABEL[m.status] ?? m.status}
                        </span>
                        {m.is_owner ? (
                          <span className="badge accent">Owner</span>
                        ) : removed ? (
                          canInvite ? (
                            <span className="acc-muted-note">Invite again to restore</span>
                          ) : null
                        ) : (
                          <select
                            className="acc-role-select"
                            aria-label={`Role for ${m.name || m.email}`}
                            value={draftRole}
                            disabled={locked || busy !== ""}
                            onChange={(e) => {
                              const val = e.target.value;
                              setRoleDraft((d) => ({ ...d, [m.user_id]: val }));
                              void changeRole(m, val);
                            }}
                          >
                            {roleData.roles
                              .filter((r) => r.key !== "owner")
                              .map((r) => (
                                <option key={r.key} value={r.key}>
                                  {r.name}
                                </option>
                              ))}
                          </select>
                        )}
                      </span>
                      {!m.is_owner && !removed && (
                        <div className="acc-member-actions">
                          {canManageRoles && (
                            <button
                              type="button"
                              className="ghost btn-sm"
                              onClick={() => openOverrides(m)}
                            >
                              {overrideFor === m.user_id ? "Close" : "Permissions"}
                            </button>
                          )}
                          {canManageMembers && !isSelf && m.status === "active" && (
                            <button
                              type="button"
                              className="ghost btn-sm"
                              disabled={busy !== ""}
                              onClick={() => void memberAction(m, "suspend")}
                            >
                              Suspend
                            </button>
                          )}
                          {canManageMembers && !isSelf && m.status === "suspended" && (
                            <button
                              type="button"
                              className="ghost btn-sm"
                              disabled={busy !== ""}
                              onClick={() => void memberAction(m, "restore")}
                            >
                              Restore
                            </button>
                          )}
                          {canManageMembers && !isSelf && (
                            <button
                              type="button"
                              className="ghost btn-sm danger-text"
                              disabled={busy !== ""}
                              onClick={() => setRemoveFor(m.user_id)}
                            >
                              Remove
                            </button>
                          )}
                        </div>
                      )}
                    </div>

                    {removeFor === m.user_id && (
                      <div className="acc-confirm">
                        <span>
                          Remove <b>{m.name || m.email}</b> from this organization? They lose access
                          at once. Their Xeem account stays.
                        </span>
                        <button
                          type="button"
                          className="btn-sm acc-danger-btn"
                          disabled={busy !== ""}
                          onClick={() => void memberAction(m, "remove")}
                        >
                          {busy.startsWith("remove:") ? "Removing…" : "Remove access"}
                        </button>
                        <button
                          type="button"
                          className="ghost btn-sm"
                          onClick={() => setRemoveFor("")}
                        >
                          Cancel
                        </button>
                      </div>
                    )}

                    {overrideFor === m.user_id && (
                      <div className="acc-overrides">
                        <div className="acc-override-head">
                          <div>
                            <b>Permission overrides for {m.name || m.email}</b>
                            <p>
                              Start from the role bundle (
                              {roleData.roles.find((r) => r.key === m.role)?.name ?? m.role}). Allow
                              adds one permission. Deny removes one and wins over every allow. Clear
                              returns to the role default.
                            </p>
                          </div>
                        </div>
                        {Object.entries(permsByGroup).map(([group, list]) => (
                          <div key={group} className="acc-perm-group">
                            <div className="acc-perm-group-title">{group}</div>
                            <div className="acc-perm-rows">
                              {list.map((p) => (
                                <div key={p.key} className="acc-perm-line">
                                  <span className="acc-perm-label">
                                    <b>{p.label}</b>
                                    <span>{p.description}</span>
                                  </span>
                                  <select
                                    aria-label={`${p.label} override`}
                                    value={overrideDraft[p.key] ?? ""}
                                    onChange={(e) =>
                                      setOverrideDraft((d) => ({
                                        ...d,
                                        [p.key]: e.target.value as any,
                                      }))
                                    }
                                  >
                                    <option value="">Role default</option>
                                    <option value="allow">Allow</option>
                                    <option value="deny">Deny</option>
                                  </select>
                                </div>
                              ))}
                            </div>
                          </div>
                        ))}
                        <div className="row" style={{ gap: 8, marginTop: 12 }}>
                          <button
                            type="button"
                            className="primary btn-sm"
                            disabled={busy !== ""}
                            onClick={() => void saveOverrides(m)}
                          >
                            {busy.startsWith("overrides:") ? "Saving…" : "Save overrides"}
                          </button>
                          <button
                            type="button"
                            className="ghost btn-sm"
                            onClick={() => setOverrideFor("")}
                          >
                            Cancel
                          </button>
                        </div>
                      </div>
                    )}
                  </div>
                );
              })}
            </div>
          )}

          {canManageRoles && roleData.roles.length > 0 && (
            <p className="acc-note">
              Use <b>Permissions</b> on a member to allow or deny one action. Use{" "}
              <b>Roles & permissions</b> to change what a whole role can do.
            </p>
          )}
        </section>
      )}

      {/* ---------------- INVITATIONS ---------------- */}
      {currentTab === "invitations" && canInvite && (
        <>
          <section className="acc-card">
            <div className="acc-card-head">
              <div>
                <h2>Invite people</h2>
                <p>
                  Invite by email, make a shareable link with a use limit, or add several emails at
                  once. Invitations expire. Email delivery uses Xeem's mail service when it is
                  configured; you can always copy the link and share it yourself.
                </p>
              </div>
            </div>
            <div className="seg acc-invite-seg">
              <button
                type="button"
                className={inviteTab === "email" ? "on" : ""}
                onClick={() => {
                  setInviteTab("email");
                  setLastInvite(null);
                }}
              >
                Email invite
              </button>
              <button
                type="button"
                className={inviteTab === "link" ? "on" : ""}
                onClick={() => {
                  setInviteTab("link");
                  setLastInvite(null);
                }}
              >
                Invite link
              </button>
              <button
                type="button"
                className={inviteTab === "bulk" ? "on" : ""}
                onClick={() => {
                  setInviteTab("bulk");
                  setLastInvite(null);
                  setBulkResult(null);
                }}
              >
                Several emails
              </button>
            </div>

            {inviteTab === "bulk" ? (
              <form className="acc-invite-form" onSubmit={sendBulk}>
                <div>
                  <label htmlFor="acc-bulk-emails">Email addresses</label>
                  <textarea
                    id="acc-bulk-emails"
                    rows={4}
                    value={bulkForm.emails}
                    onChange={(e) => setBulkForm({ ...bulkForm, emails: e.target.value })}
                    placeholder="awa@example.org&#10;musa@example.org"
                    required
                  />
                  <span className="acc-hint">
                    One email per line, or separated by commas. One invitation is made for each
                    address.
                  </span>
                </div>
                <div className="form-grid-2">
                  <div>
                    <label htmlFor="acc-bulk-role">Role</label>
                    <select
                      id="acc-bulk-role"
                      value={bulkForm.role}
                      onChange={(e) => setBulkForm({ ...bulkForm, role: e.target.value })}
                    >
                      {roleData.roles
                        .filter((r) => r.key !== "owner")
                        .map((r) => (
                          <option key={r.key} value={r.key}>
                            {r.name}
                          </option>
                        ))}
                    </select>
                  </div>
                  <div>
                    <label htmlFor="acc-bulk-exp">Expires in (days)</label>
                    <input
                      id="acc-bulk-exp"
                      type="number"
                      min={1}
                      max={90}
                      value={bulkForm.expires}
                      onChange={(e) => setBulkForm({ ...bulkForm, expires: e.target.value })}
                    />
                  </div>
                </div>
                <div className="row" style={{ gap: 8 }}>
                  <button type="submit" className="primary btn-sm" disabled={busy !== ""}>
                    {busy === "bulk" ? "Creating invitations…" : "Create invitations"}
                  </button>
                </div>
                {bulkResult && (
                  <div className="acc-bulk-result">
                    {bulkResult.map((r, i) => (
                      <div key={i} className="acc-bulk-line">
                        <span>{r.email}</span>
                        <span className={`badge ${r.error ? "bad" : "good"}`}>
                          {r.error ? r.error : "Invited"}
                        </span>
                      </div>
                    ))}
                  </div>
                )}
              </form>
            ) : (
              <form className="acc-invite-form" onSubmit={createInvite}>
                {inviteTab === "email" ? (
                  <div>
                    <label htmlFor="acc-inv-email">Email address</label>
                    <input
                      id="acc-inv-email"
                      type="email"
                      value={inviteForm.email}
                      onChange={(e) => setInviteForm({ ...inviteForm, email: e.target.value })}
                      placeholder="person@example.org"
                      required
                    />
                    <span className="acc-hint">
                      The invitation is tied to this email. If the person already has a Xeem
                      account, they sign in to accept it.
                    </span>
                  </div>
                ) : (
                  <div>
                    <label htmlFor="acc-inv-uses">Number of people who can use this link</label>
                    <input
                      id="acc-inv-uses"
                      type="number"
                      min={1}
                      max={1000}
                      value={inviteForm.maxUses}
                      onChange={(e) => setInviteForm({ ...inviteForm, maxUses: e.target.value })}
                      required
                    />
                    <span className="acc-hint">
                      The link works until it is used this many times or until it expires. Share it
                      only with people you trust.
                    </span>
                  </div>
                )}
                <div className="form-grid-2">
                  <div>
                    <label htmlFor="acc-inv-role">Role</label>
                    <select
                      id="acc-inv-role"
                      value={inviteForm.role}
                      onChange={(e) => setInviteForm({ ...inviteForm, role: e.target.value })}
                    >
                      {roleData.roles
                        .filter((r) => r.key !== "owner")
                        .map((r) => (
                          <option key={r.key} value={r.key}>
                            {r.name}
                          </option>
                        ))}
                    </select>
                  </div>
                  <div>
                    <label htmlFor="acc-inv-exp">Expires in (days)</label>
                    <input
                      id="acc-inv-exp"
                      type="number"
                      min={1}
                      max={90}
                      value={inviteForm.expires}
                      onChange={(e) => setInviteForm({ ...inviteForm, expires: e.target.value })}
                    />
                  </div>
                </div>
                <div className="row" style={{ gap: 8 }}>
                  <button type="submit" className="primary btn-sm" disabled={busy !== ""}>
                    {busy === "invite"
                      ? "Creating…"
                      : inviteTab === "link"
                        ? "Create invite link"
                        : "Send invitation"}
                  </button>
                </div>
              </form>
            )}

            {lastInvite?.invite_url && (
              <div className="acc-linkbox">
                <div>
                  <b>
                    {lastInvite.kind === "link"
                      ? "Invitation link"
                      : "Invitation link for " + (lastInvite.email || "this person")}
                  </b>
                  <span>
                    Give this link to{" "}
                    {lastInvite.kind === "link"
                      ? "the people you are inviting"
                      : "the invited person"}
                    . It expires {dateShort(lastInvite.expires_at)} and works{" "}
                    {lastInvite.max_uses === 1 ? "once" : `up to ${lastInvite.max_uses} times`}.
                  </span>
                </div>
                <div className="acc-linkrow">
                  <input
                    readOnly
                    value={lastInvite.invite_url}
                    aria-label="Invitation link"
                    onFocus={(e) => e.currentTarget.select()}
                  />
                  <button
                    type="button"
                    className="primary btn-sm"
                    onClick={() => void copyText(lastInvite.invite_url!)}
                  >
                    <IconCopy width={14} height={14} /> Copy link
                  </button>
                </div>
              </div>
            )}
          </section>

          <section className="acc-card">
            <div className="acc-card-head">
              <div>
                <h2>Invitations</h2>
                <p>
                  Pending invitations can be resent with a new link or cancelled. A resend makes the
                  old link stop working.
                </p>
              </div>
            </div>
            {invites.length === 0 ? (
              <div className="acc-empty">
                No invitations yet. Use the form above to invite a person.
              </div>
            ) : (
              <div className="acc-table-wrap">
                <table className="acc-table">
                  <thead>
                    <tr>
                      <th>Invited</th>
                      <th>Email / link</th>
                      <th>Role</th>
                      <th>Status</th>
                      <th>Expires</th>
                      <th>Uses</th>
                      <th />
                    </tr>
                  </thead>
                  <tbody>
                    {invites.map((inv) => (
                      <tr key={inv.id}>
                        <td>
                          {dateShort(inv.created_at)}
                          {inv.invited_by_name ? (
                            <span className="acc-hint"> by {inv.invited_by_name}</span>
                          ) : null}
                        </td>
                        <td>{inv.kind === "email" ? inv.email : "Shareable link"}</td>
                        <td>{inv.role_label}</td>
                        <td>
                          <span className={`badge ${STATUS_STYLE[inv.status] ?? "muted"}`}>
                            {STATUS_LABEL[inv.status] ?? inv.status}
                          </span>
                        </td>
                        <td>{dateTimeShort(inv.expires_at)}</td>
                        <td>
                          {inv.uses}/{inv.max_uses}
                        </td>
                        <td>
                          {inv.status === "pending" && (
                            <div className="row" style={{ gap: 6, justifyContent: "flex-end" }}>
                              {inv.kind === "email" && (
                                <button
                                  type="button"
                                  className="ghost btn-sm"
                                  disabled={busy !== ""}
                                  onClick={() => void resendInvite(inv.id)}
                                >
                                  {busy === "resend:" + inv.id ? "Resending…" : "Resend"}
                                </button>
                              )}
                              <button
                                type="button"
                                className="ghost btn-sm danger-text"
                                disabled={busy !== ""}
                                onClick={() => void revokeInvite(inv.id)}
                              >
                                {busy === "revoke:" + inv.id ? "Cancelling…" : "Cancel"}
                              </button>
                            </div>
                          )}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </section>
        </>
      )}

      {/* ---------------- ROLES ---------------- */}
      {currentTab === "roles" && (
        <>
          <section className="acc-card">
            <div className="acc-card-head">
              <div>
                <h2>Roles and permissions</h2>
                <p>
                  A role is a bundle of permissions. Change a role to change what every member with
                  that role can do. The owner always has every permission. Only an owner can
                  transfer ownership or delete the organization.
                </p>
              </div>
            </div>
            {roleData.roles.length === 0 ? (
              <div className="acc-empty">No roles yet.</div>
            ) : (
              <div className="acc-rolegrid">
                {roleData.roles.map((r) => (
                  <div
                    key={r.key}
                    className={`acc-rolecard${roleEdit === r.key ? " is-editing" : ""}`}
                  >
                    <div className="acc-rolecard-head">
                      <div>
                        <b>{r.name}</b>
                        {r.is_system ? (
                          <span className="badge muted">Built-in</span>
                        ) : (
                          <span className="badge accent">Custom</span>
                        )}
                      </div>
                      <span className="acc-hint">
                        {r.member_count} member{r.member_count === 1 ? "" : "s"}
                      </span>
                    </div>
                    <p>{r.description || "No description."}</p>
                    <div className="acc-rolecard-perms">
                      {r.key === "owner" ? (
                        <span className="badge accent">All permissions</span>
                      ) : (
                        <span>
                          {r.permissions.length} of {roleData.permissions.length} permissions
                        </span>
                      )}
                    </div>
                    {canManageRoles && (
                      <div className="row" style={{ gap: 6 }}>
                        <button type="button" className="ghost btn-sm" onClick={() => editRole(r)}>
                          {roleEdit === r.key ? "Editing…" : "Edit"}
                        </button>
                        {!r.is_system && (
                          <button
                            type="button"
                            className="ghost btn-sm danger-text"
                            disabled={busy !== "" || r.member_count > 0}
                            title={r.member_count > 0 ? "Move members to another role first" : ""}
                            onClick={() => void deleteCustomRole(r.key)}
                          >
                            Delete
                          </button>
                        )}
                      </div>
                    )}
                  </div>
                ))}
              </div>
            )}
            {!canManageRoles && (
              <p className="acc-note">
                You can view roles. Only a member with “Manage roles and permissions” can change
                them. {roleData.can_manage ? "" : ""}
              </p>
            )}
          </section>

          {canManageRoles &&
            roleEdit &&
            (() => {
              const role = roleData.roles.find((r) => r.key === roleEdit);
              if (!role) return null;
              return (
                <section className="acc-card acc-roleedit">
                  <div className="acc-card-head">
                    <div>
                      <h2>Edit {role.name}</h2>
                      <p>
                        {role.key === "owner"
                          ? "The owner role always has every permission and cannot be reduced."
                          : "Tick the permissions this role gives. Each member gets this bundle unless you add an allow or deny override on that member."}
                      </p>
                    </div>
                    <button type="button" className="ghost btn-sm" onClick={() => setRoleEdit("")}>
                      <IconX width={14} height={14} /> Close
                    </button>
                  </div>
                  <form onSubmit={saveRole}>
                    <div className="form-grid-2">
                      <div>
                        <label htmlFor="acc-role-name">Role name</label>
                        <input
                          id="acc-role-name"
                          value={roleName}
                          onChange={(e) => setRoleName(e.target.value)}
                          disabled={role.is_system}
                          maxLength={60}
                          required
                        />
                        {role.is_system && (
                          <span className="acc-hint">
                            Built-in role names cannot change. Copy it to a custom role to make a
                            new one.
                          </span>
                        )}
                      </div>
                      <div>
                        <label htmlFor="acc-role-desc">Description</label>
                        <input
                          id="acc-role-desc"
                          value={roleDesc}
                          onChange={(e) => setRoleDesc(e.target.value)}
                          maxLength={300}
                          placeholder="What this role is for"
                        />
                      </div>
                    </div>
                    {role.key !== "owner" && (
                      <div className="acc-perm-groups">
                        {Object.entries(permsByGroup).map(([group, list]) => (
                          <div key={group} className="acc-perm-group">
                            <div className="acc-perm-group-title">{group}</div>
                            <div className="acc-check-grid">
                              {list.map((p) => (
                                <label key={p.key} className="acc-check">
                                  <input
                                    type="checkbox"
                                    checked={Boolean(rolePerms[p.key])}
                                    onChange={(e) =>
                                      setRolePerms((d) => ({ ...d, [p.key]: e.target.checked }))
                                    }
                                  />
                                  <span>
                                    <b>{p.label}</b>
                                    <span>{p.description}</span>
                                  </span>
                                </label>
                              ))}
                            </div>
                          </div>
                        ))}
                      </div>
                    )}
                    <div className="row" style={{ gap: 8, marginTop: 14 }}>
                      <button type="submit" className="primary btn-sm" disabled={busy !== ""}>
                        {busy === "role-save" ? "Saving…" : "Save role"}
                      </button>
                      <button
                        type="button"
                        className="ghost btn-sm"
                        onClick={() => setRoleEdit("")}
                      >
                        Cancel
                      </button>
                    </div>
                  </form>
                </section>
              );
            })()}

          {canManageRoles && (
            <section className="acc-card">
              <div className="acc-card-head">
                <div>
                  <h2>Create a custom role</h2>
                  <p>
                    Start from an existing role and change the bundle. Give the role a name your
                    team will understand, such as “Payroll officer” or “Branch accountant”.
                  </p>
                </div>
              </div>
              <form className="acc-invite-form" onSubmit={createCustomRole}>
                <div className="form-grid-3">
                  <div>
                    <label htmlFor="acc-new-role-name">Role name</label>
                    <input
                      id="acc-new-role-name"
                      value={newRole.name}
                      onChange={(e) => setNewRole({ ...newRole, name: e.target.value })}
                      placeholder="Payroll officer"
                      required
                      maxLength={60}
                    />
                  </div>
                  <div>
                    <label htmlFor="acc-new-role-base">Copy permissions from</label>
                    <select
                      id="acc-new-role-base"
                      value={newRole.base}
                      onChange={(e) => setNewRole({ ...newRole, base: e.target.value })}
                    >
                      {roleData.roles
                        .filter((r) => r.key !== "owner")
                        .map((r) => (
                          <option key={r.key} value={r.key}>
                            {r.name}
                          </option>
                        ))}
                    </select>
                  </div>
                  <div>
                    <label htmlFor="acc-new-role-desc">Description</label>
                    <input
                      id="acc-new-role-desc"
                      value={newRole.description}
                      onChange={(e) => setNewRole({ ...newRole, description: e.target.value })}
                      placeholder="Optional"
                      maxLength={300}
                    />
                  </div>
                </div>
                <div className="row" style={{ gap: 8 }}>
                  <button type="submit" className="primary btn-sm" disabled={busy !== ""}>
                    {busy === "role-new" ? "Creating…" : "Create role"}
                  </button>
                </div>
              </form>
            </section>
          )}
        </>
      )}

      {/* ---------------- OWNERSHIP ---------------- */}
      {currentTab === "ownership" && (
        <section className="acc-card">
          <div className="acc-card-head">
            <div>
              <h2>Ownership</h2>
              <p>
                Each organization has one owner. The owner has every permission and is the only one
                who can transfer ownership or close the organization. An ownership transfer takes
                two steps: the owner starts it, and the new owner accepts it. Nothing changes until
                the other person accepts.
              </p>
            </div>
            <span className="acc-ava">
              <IconShield width={16} height={16} />
            </span>
          </div>

          <div className="acc-ownerline">
            <span className="acc-ava">
              {owner ? initials(owner.name || "", owner.email || "") : "—"}
            </span>
            <span className="acc-member-main">
              <span className="acc-member-name">
                {owner
                  ? `${owner.name || owner.email}${owner.user_id === me?.user_id ? " (you)" : ""}`
                  : "Owner not listed"}
              </span>
              <span className="acc-member-email">{owner?.email ?? ""} · Current owner</span>
            </span>
          </div>

          {transfers.length > 0 && (
            <div className="acc-transferlist">
              {transfers.map((t) => (
                <div key={t.id} className="acc-transfer">
                  <div>
                    <b>
                      {t.from_name || t.from_email} → {t.to_name || t.to_email}
                    </b>
                    <span>
                      Started {dateShort(t.created_at)} · Expires {dateTimeShort(t.expires_at)} ·{" "}
                      <span className={`badge ${STATUS_STYLE[t.status] ?? "muted"}`}>
                        {STATUS_LABEL[t.status] ?? t.status}
                      </span>
                      {t.incoming ? " · Waiting for you" : " · Waiting for the new owner"}
                    </span>
                  </div>
                  <div className="row" style={{ gap: 6 }}>
                    {t.incoming && t.status === "pending" && (
                      <button
                        type="button"
                        className="primary btn-sm"
                        disabled={busy !== ""}
                        onClick={() => void acceptTransfer(t.id)}
                      >
                        {busy === "transfer-accept" ? "Accepting…" : "Accept ownership"}
                      </button>
                    )}
                    {t.outgoing && t.status === "pending" && canTransfer && (
                      <button
                        type="button"
                        className="ghost btn-sm"
                        disabled={busy !== ""}
                        onClick={() => void cancelTransfer(t.id)}
                      >
                        Cancel transfer
                      </button>
                    )}
                  </div>
                </div>
              ))}
            </div>
          )}

          {canTransfer ? (
            outgoing.length > 0 ? (
              <p className="acc-note">
                A transfer is already pending. Cancel it first to choose a different person.
              </p>
            ) : activeMembers.filter((m) => !m.is_owner && m.user_id !== me?.user_id).length ===
              0 ? (
              <p className="acc-note">
                There is no other active member to transfer ownership to. Invite a person and wait
                until they join first.
              </p>
            ) : (
              <form className="acc-transferform" onSubmit={startTransfer}>
                <div className="form-grid-2">
                  <div>
                    <label htmlFor="acc-owner-target">New owner</label>
                    <select
                      id="acc-owner-target"
                      value={transferTo}
                      onChange={(e) => setTransferTo(e.target.value)}
                      required
                    >
                      <option value="">Choose an active member</option>
                      {activeMembers
                        .filter((m) => !m.is_owner && m.user_id !== me?.user_id)
                        .map((m) => (
                          <option key={m.user_id} value={m.user_id}>
                            {m.name || m.email} · {m.email}
                          </option>
                        ))}
                    </select>
                  </div>
                  <div style={{ display: "flex", alignItems: "flex-end" }}>
                    <button
                      type="submit"
                      className="primary btn-sm"
                      disabled={busy !== "" || !transferTo}
                    >
                      {busy === "transfer" ? "Starting…" : "Start ownership transfer"}
                    </button>
                  </div>
                </div>
                <p className="acc-note">
                  The new person must accept. After they accept, they become the owner and you
                  become an administrator. If they do not accept before the transfer expires,
                  nothing changes.
                </p>
              </form>
            )
          ) : (
            <p className="acc-note">
              Only the current owner can start an ownership transfer.
              {incoming.length === 0
                ? " You can accept a transfer if the owner sends one to you."
                : ""}
            </p>
          )}
        </section>
      )}

      {/* ---------------- LIMITS ---------------- */}
      {currentTab === "limits" && (
        <section className="acc-card">
          <div className="acc-card-head">
            <div>
              <h2>Approval limits</h2>
              <p>
                Money limits for pay runs. A person must always approve. The agent can never
                approve, post, or pay.
              </p>
            </div>
            <span className="acc-ava">
              <IconShield width={16} height={16} />
            </span>
          </div>
          <form className="acc-limit" onSubmit={saveLimits}>
            <div className="acc-limit-row">
              <span className="acc-limit-label">
                <b>Second approver over</b>Runs over this total need a second manager.
              </span>
              <input
                type="number"
                min="0"
                step={amountStep()}
                value={limitForm.limit}
                onChange={(e) => setLimitForm({ ...limitForm, limit: e.target.value })}
                placeholder="0"
                aria-label="Second approver limit in organization currency"
                disabled={!canChangeLimits}
              />
            </div>
            <div className="acc-limit-row">
              <span className="acc-limit-label">
                <b>Xeem may prepare up to</b>Above this, Xeem cannot prepare a pay run alone.
              </span>
              <input
                type="number"
                min="0"
                step={amountStep()}
                value={limitForm.agentMax}
                onChange={(e) => setLimitForm({ ...limitForm, agentMax: e.target.value })}
                placeholder="0"
                aria-label="Agent prepare limit"
                disabled={!canChangeLimits}
              />
            </div>
            <div className="acc-limit-row">
              <span className="acc-limit-label">
                <b>Ask for a second approver</b>On by default when a run is over the limit.
              </span>
              <input
                type="checkbox"
                checked={limitForm.second}
                onChange={(e) => setLimitForm({ ...limitForm, second: e.target.checked })}
                aria-label="Require a second approver"
                disabled={!canChangeLimits}
              />
            </div>
            <div className="acc-actions">
              <button
                type="submit"
                className="primary btn-sm"
                disabled={!canChangeLimits || busy === "limits"}
              >
                {busy === "limits" ? "Saving…" : "Save limits"}
              </button>
              <button
                type="button"
                className="ghost btn-sm"
                onClick={testLimits}
                disabled={loading}
              >
                Test on last 3 months
              </button>
            </div>
            {testNote && <div className="acc-test">{testNote}</div>}
            <p className="acc-note">
              0 means no limit. The person who prepares a run cannot approve it. This rule is always
              on.
            </p>
            {limits.has_row && (
              <p className="acc-note">
                Current:{" "}
                {limits.limit_cents > 0
                  ? `${moneyFmt(limits.limit_cents)} needs a second approver`
                  : "no approval limit"}
                ; Xeem prepares up to{" "}
                {limits.agent_max_cents > 0 ? moneyFmt(limits.agent_max_cents) : "any amount"}.
              </p>
            )}
            {!canChangeLimits && (
              <p className="acc-note">
                You can see these limits. Only an owner, administrator, or manager with approval
                permission can change them.
              </p>
            )}
          </form>
        </section>
      )}
    </div>
  );
}
