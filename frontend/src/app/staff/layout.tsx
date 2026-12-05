"use client";

import Link from "next/link";
import { useEffect } from "react";
import { usePathname, useRouter } from "next/navigation";
import { BookOpen, ClipboardCheck, Plus } from "lucide-react";
import { useAuthStore } from "@/store/auth.store";
import { roleHome } from "@/permissions/roles";

const staffRoles = ["course_author", "course_reviewer", "admin", "super_admin"];

export default function StaffLayout({ children }: { children: React.ReactNode }) {
  const user = useAuthStore((state) => state.user);
  const authenticated = useAuthStore((state) => state.isAuthenticated);
  const restoring = useAuthStore((state) => state.isRestoring);
  const router = useRouter();
  const pathname = usePathname();

  useEffect(() => {
    if (restoring) return;
    if (!authenticated) {
      router.replace(`/login?callbackUrl=${encodeURIComponent(pathname)}`);
      return;
    }
    if (!staffRoles.includes(user?.role ?? "")) router.replace(roleHome(user?.role));
  }, [authenticated, restoring, user?.role, router, pathname]);

  if (restoring || !authenticated || !staffRoles.includes(user?.role ?? "")) {
    return <div className="min-h-screen bg-background-secondary" aria-busy="true" />;
  }

  return (
    <div className="min-h-screen bg-background-secondary">
      <header className="border-b border-border bg-card">
        <div className="container-page flex min-h-16 flex-wrap items-center justify-between gap-3 py-3">
          <Link href="/staff/courses" className="font-heading text-lg font-bold text-text">Courverse Studio</Link>
          <nav aria-label="Staff navigation" className="flex items-center gap-4 text-sm">
            <Link href="/staff/courses" className="inline-flex items-center gap-1.5 text-text-secondary hover:text-primary"><BookOpen className="h-4 w-4" /> Courses</Link>
            <Link href="/staff/courses/new" className="inline-flex items-center gap-1.5 text-text-secondary hover:text-primary"><Plus className="h-4 w-4" /> New course</Link>
            {(user?.role === "course_reviewer" || user?.role === "admin" || user?.role === "super_admin") && <Link href="/staff/review" className="inline-flex items-center gap-1.5 text-text-secondary hover:text-primary"><ClipboardCheck className="h-4 w-4" /> Review queue</Link>}
          </nav>
          <span className="text-xs text-text-secondary">{user?.firstName || user?.email}</span>
        </div>
      </header>
      <main className="container-page py-8">{children}</main>
    </div>
  );
}
