import type { Metadata } from "next";
import AuthScreen from "../auth-form";

export const metadata: Metadata = {
  title: "Create your workspace",
  description: "Create your Xeem workspace and bring people, payroll, and books into one place.",
};

export default function SignupPage() {
  return <AuthScreen mode="signup" />;
}
