import type { Metadata } from "next";
import AuthScreen from "../auth-form";

export const metadata: Metadata = {
  title: "Sign in",
  description: "Sign in to Xeem to review what the agents have prepared for you.",
};

export default function LoginPage() {
  return <AuthScreen mode="login" />;
}
