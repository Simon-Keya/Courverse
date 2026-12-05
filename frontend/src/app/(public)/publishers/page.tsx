import { redirect } from "next/navigation";

// External publisher accounts are not part of the current Courverse model.
// Course creation and review are handled by internal staff roles in Course Studio.
export default function LegacyPublishersPage() {
  redirect("/courses");
}
