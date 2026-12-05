import { redirect } from "next/navigation";

// Compatibility route for bookmarks from the legacy publisher workspace.
// Course authoring, review and staff assignments now live in the internal staff workspace.
export default function LegacyPublisherWorkspaceLayout({ children }: { children: React.ReactNode }) {
  void children;
  redirect("/staff/courses");
}
