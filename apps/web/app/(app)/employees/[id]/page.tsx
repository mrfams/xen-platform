import type { Metadata } from "next";
import EmployeeProfileClient from "./client";

export const instant = false;

export const metadata: Metadata = {
  title: "Person",
  description: "One person's record in Xeem: details, contracts, documents, leave, and more.",
  robots: { index: false, follow: false },
};

export default async function EmployeeProfilePage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  return <EmployeeProfileClient employeeId={id} />;
}
