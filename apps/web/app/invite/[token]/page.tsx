import type { Metadata } from "next";
import InviteClient from "./client";

export const instant = false;

export const metadata: Metadata = {
  title: "Join an organization",
  description: "Accept your Flow invitation and join your organization.",
  robots: { index: false, follow: false },
};

export default async function InvitePage({ params }: { params: Promise<{ token: string }> }) {
  const { token } = await params;
  return <InviteClient token={token} />;
}
