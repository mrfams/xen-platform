import { redirect } from "next/navigation";

// Old link. Home now holds the work stream and the result panel.
export default function Page() {
  redirect("/home");
}
