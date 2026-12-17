"use client";

import { useSearchParams } from "next/navigation";
import ContactForm from "./ContactForm";

const topics = ["general", "sales", "security", "support", "partner"];

export default function ContactTopic() {
  const sp = useSearchParams();
  const t = sp.get("topic") ?? "general";
  return <ContactForm initialTopic={topics.includes(t) ? t : "general"} />;
}
