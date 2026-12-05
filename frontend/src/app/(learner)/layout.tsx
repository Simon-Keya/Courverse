"use client";

import { useEffect, useState } from "react";
import { usePathname, useRouter } from "next/navigation";
import { LearnerSidebar } from "@/components/layout/LearnerSidebar";
import { LearnerTopbar } from "@/components/layout/LearnerTopbar";
import { useAuthStore } from "@/store/auth.store";
import { isRoleAllowed, roleHome } from "@/permissions/roles";

export default function LearnerLayout({ children }: { children: React.ReactNode }) {
  const [mobileOpen, setMobileOpen] = useState(false);
  const pathname = usePathname();
  const router = useRouter();
  const user = useAuthStore((state) => state.user);
  const authenticated = useAuthStore((state) => state.isAuthenticated);
  const restoring = useAuthStore((state) => state.isRestoring);
  const allowed = isRoleAllowed(pathname ?? "/dashboard", user?.role);

  useEffect(() => {
    if (restoring) return;
    if (!authenticated) {
      router.replace(`/login?callbackUrl=${encodeURIComponent(pathname ?? "/dashboard")}`);
      return;
    }
    if (!allowed) router.replace(roleHome(user?.role));
  }, [restoring, authenticated, allowed, user?.role, router, pathname]);

  if (restoring || !authenticated || !allowed) {
    return <div className="min-h-screen bg-background-secondary" aria-busy="true" />;
  }

  const isPlayer = pathname?.includes("/learn");

  // Full-screen course player — skip chrome
  if (isPlayer) {
    return <>{children}</>;
  }

  return (
    <div className="min-h-screen bg-background-secondary lg:flex">
      <aside className="hidden w-64 shrink-0 border-r border-border bg-white lg:block">
        <div className="sticky top-0 h-screen">
          <LearnerSidebar />
        </div>
      </aside>

      {mobileOpen && (
        <div className="fixed inset-0 z-50 lg:hidden">
          <div className="absolute inset-0 bg-black/30" onClick={() => setMobileOpen(false)} />
          <aside className="absolute inset-y-0 left-0 w-72 bg-white shadow-md">
            <LearnerSidebar onNavigate={() => setMobileOpen(false)} />
          </aside>
        </div>
      )}

      <div className="flex min-h-screen flex-1 flex-col">
        <LearnerTopbar onMenuClick={() => setMobileOpen(true)} />
        <main className="flex-1">{children}</main>
      </div>
    </div>
  );
}
