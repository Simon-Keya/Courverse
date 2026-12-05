"use client";

import { useEffect, useState } from "react";
import { usePathname, useRouter } from "next/navigation";
import {
  LayoutDashboard,
  Users,
  BookOpen,
  Building2,
  CreditCard,
  FolderTree,
  Trophy,
  Flag,
  Settings,
  ScrollText,
  Award,
} from "lucide-react";
import { DashboardSidebar, DashboardNavItem } from "@/components/layout/DashboardSidebar";
import { DashboardTopbar } from "@/components/layout/DashboardTopbar";
import { useAuthStore } from "@/store/auth.store";
import { roleHome } from "@/permissions/roles";

const navItems: DashboardNavItem[] = [
  { href: "/admin/dashboard", label: "Dashboard", icon: LayoutDashboard },
  { href: "/admin/users", label: "Users", icon: Users },
  { href: "/admin/courses", label: "Courses", icon: BookOpen },
  { href: "/admin/publishers", label: "Staff contributors", icon: Building2 },
  { href: "/admin/payments", label: "Payments", icon: CreditCard },
  { href: "/admin/categories", label: "Categories", icon: FolderTree },
  { href: "/admin/rewards", label: "Rewards", icon: Trophy },
  { href: "/admin/certificates", label: "Certificates", icon: Award },
  { href: "/admin/reports", label: "Reports", icon: Flag },
  { href: "/admin/settings", label: "Operations", icon: Settings },
  { href: "/admin/logs", label: "Logs", icon: ScrollText },
];

export default function AdminLayout({ children }: { children: React.ReactNode }) {
  const [mobileOpen, setMobileOpen] = useState(false);
  const user = useAuthStore((s) => s.user);
  const isAuthenticated = useAuthStore((s) => s.isAuthenticated);
  const restoring = useAuthStore((s) => s.isRestoring);
  const router = useRouter();
  const pathname = usePathname();

  useEffect(() => {
    if (restoring) return;
    if (!isAuthenticated) {
      router.replace(`/login?callbackUrl=${encodeURIComponent(pathname ?? "/admin/dashboard")}`);
      return;
    }
    const role = user?.role;
    if (role !== "admin" && role !== "super_admin") {
      router.replace(roleHome(role));
    }
  }, [restoring, isAuthenticated, user, router, pathname]);

  if (restoring || !isAuthenticated || (user?.role !== "admin" && user?.role !== "super_admin")) {
    return <div className="min-h-screen bg-background-secondary" aria-busy="true" />;
  }

  const displayName =
    [user?.firstName, user?.lastName].filter(Boolean).join(" ") ||
    user?.username ||
    user?.email ||
    "Admin";

  return (
    <div className="min-h-screen bg-background-secondary lg:flex">
      <aside className="hidden w-64 shrink-0 border-r border-border bg-card lg:block">
        <div className="sticky top-0 h-screen">
          <DashboardSidebar navItems={navItems} roleLabel="Admin" />
        </div>
      </aside>

      {mobileOpen && (
        <div className="fixed inset-0 z-50 lg:hidden">
          <div
            className="absolute inset-0 bg-black/30"
            onClick={() => setMobileOpen(false)}
            onKeyDown={() => {}}
            role="presentation"
          />
          <aside className="absolute inset-y-0 left-0 w-72 bg-card shadow-md">
            <DashboardSidebar
              navItems={navItems}
              roleLabel="Admin"
              onNavigate={() => setMobileOpen(false)}
            />
          </aside>
        </div>
      )}

      <div className="flex min-h-screen flex-1 flex-col">
        <DashboardTopbar
          onMenuClick={() => setMobileOpen(true)}
          searchPlaceholder="Search users, courses, reports…"
          userName={displayName}
          userAvatarUrl={user?.avatarUrl || "/placeholder-course.jpg"}
          profileHref="/admin/settings"
          notificationCount={0}
        />
        <main className="flex-1">{children}</main>
      </div>
    </div>
  );
}
