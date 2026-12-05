"use client";

import { useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { Menu, Search, Bell, ChevronDown } from "lucide-react";
import { authApi } from "@/api/modules/auth";
import { useAuthStore } from "@/store/auth.store";

export function LearnerTopbar({ onMenuClick }: { onMenuClick: () => void }) {
  const [notifOpen, setNotifOpen] = useState(false);
  const [userOpen, setUserOpen] = useState(false);
  const router = useRouter();
  const user = useAuthStore((state) => state.user);
  const clearAuth = useAuthStore((state) => state.logout);
  // The current Go API does not expose notification endpoints yet.
  const displayName =
    [user?.firstName, user?.lastName].filter(Boolean).join(" ") ||
    user?.username ||
    user?.email ||
    "Learner";
  const initials = displayName
    .split(/\s+/)
    .slice(0, 2)
    .map((part) => part.charAt(0).toUpperCase())
    .join("");

  async function handleLogout() {
    await authApi.logout().catch(() => undefined);
    clearAuth();
    router.replace("/login");
  }

  return (
    <header className="sticky top-0 z-30 flex h-16 items-center gap-4 border-b border-border bg-white/90 px-4 backdrop-blur-md sm:px-6">
      <button onClick={onMenuClick} aria-label="Open menu" className="rounded-btn p-2 text-text-secondary hover:bg-background-secondary lg:hidden">
        <Menu className="h-5 w-5" />
      </button>

      <div className="hidden max-w-sm flex-1 items-center gap-2 rounded-input border border-border bg-background-secondary px-3 py-2 text-sm text-text-secondary sm:flex">
        <Search className="h-4 w-4" />
        <span>Search courses…</span>
      </div>

      <div className="ml-auto flex items-center gap-2 sm:gap-3">
        <div className="relative">
          <button
            aria-label="Notifications"
            aria-expanded={notifOpen}
            onClick={() => setNotifOpen((value) => !value)}
            className="relative rounded-full p-2 text-text-secondary hover:bg-background-secondary hover:text-text"
          >
            <Bell className="h-5 w-5" />
          </button>

          {notifOpen && (
            <div className="absolute right-0 mt-2 w-80 rounded-card border border-border bg-white shadow-md">
              <div className="flex items-center justify-between border-b border-border px-4 py-3">
                <p className="text-sm font-semibold text-text">Notifications</p>
                <Link href="/notifications" onClick={() => setNotifOpen(false)} className="text-xs font-medium text-primary hover:text-primary-hover">
                  View all
                </Link>
              </div>
              <div className="max-h-80 overflow-y-auto">
                <p className="px-4 py-5 text-sm text-text-secondary">
                  Notifications are not available yet.
                </p>
              </div>
            </div>
          )}
        </div>

        <div className="relative">
          <button
            aria-label="Open account menu"
            aria-expanded={userOpen}
            onClick={() => setUserOpen((value) => !value)}
            className="flex items-center gap-2 rounded-full p-1 pr-2 hover:bg-background-secondary"
          >
            <span aria-hidden="true" className="flex h-8 w-8 items-center justify-center rounded-full bg-primary text-xs font-semibold text-white">
              {initials || "L"}
            </span>
            <ChevronDown className="hidden h-4 w-4 text-text-secondary sm:block" />
          </button>

          {userOpen && (
            <div className="absolute right-0 mt-2 w-56 rounded-card border border-border bg-white p-2 shadow-md">
              <div className="border-b border-border px-3 py-2.5">
                <p className="text-sm font-semibold text-text">{displayName}</p>
                <p className="text-xs text-text-secondary">{user?.email}</p>
              </div>
              <Link href="/profile" onClick={() => setUserOpen(false)} className="block rounded-btn px-3 py-2 text-sm text-text hover:bg-background-secondary">
                Profile
              </Link>
              <Link href="/profile/settings" onClick={() => setUserOpen(false)} className="block rounded-btn px-3 py-2 text-sm text-text hover:bg-background-secondary">
                Settings
              </Link>
              <button type="button" onClick={() => void handleLogout()} className="block w-full rounded-btn px-3 py-2 text-left text-sm text-error hover:bg-red-50">
                Log out
              </button>
            </div>
          )}
        </div>
      </div>
    </header>
  );
}
