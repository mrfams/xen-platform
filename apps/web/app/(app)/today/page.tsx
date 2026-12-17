import { redirect } from "next/navigation";

// Old link. Home holds the work stream.
export default function Page() {
  redirect("/home");
}
