import { redirect } from "next/navigation";

// Old link. Home is the start screen.
export default function Page() {
  redirect("/home");
}
