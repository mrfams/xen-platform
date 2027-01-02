import { ReactNode } from "react";

export type EmptyStateProps = {
  title: string;
  body?: string;
  action?: ReactNode;
  icon?: ReactNode;
  className?: string;
};

export function EmptyState({ title, body, action, icon, className }: EmptyStateProps) {
  return (
    <div className={className ?? "empty-state"}>
      {icon ? <div className="empty-state-icon">{icon}</div> : null}
      <div className="empty-state-title">{title}</div>
      {body ? <p className="muted empty-state-body">{body}</p> : null}
      {action ? <div className="empty-state-action">{action}</div> : null}
    </div>
  );
}

export default EmptyState;
