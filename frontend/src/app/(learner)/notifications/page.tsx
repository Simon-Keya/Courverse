"use client";

import Link from "next/link";
import { Bell } from "lucide-react";
import { useAuthStore } from "@/store/auth.store";

export default function NotificationsPage() {
  const isAuthenticated = useAuthStore((state) => state.isAuthenticated);

  if (!isAuthenticated) {
    return (
      <div className="container-page py-16 text-center">
        <Bell className="mx-auto h-12 w-12 text-text-secondary" />
        <h1 className="mt-4 font-heading text-2xl font-bold text-text">Notifications</h1>
        <p className="mt-2 text-text-secondary">Log in to access your learner workspace.</p>
        <Link href="/login" className="mt-6 inline-block text-primary hover:underline">
          Log in
        </Link>
      </div>
    );
  }

  return (
    <div className="container-page py-16 text-center">
      <Bell className="mx-auto h-12 w-12 text-text-secondary" />
      <h1 className="mt-4 font-heading text-2xl font-bold text-text">Notifications</h1>
      <p className="mx-auto mt-2 max-w-md text-text-secondary">
        Notifications are not available yet. This page will show account and learning updates when the backend notification service is implemented.
      </p>
      <Link href="/my-learning" className="mt-6 inline-block text-primary hover:underline">
        Return to my learning
      </Link>
    </div>
  );
}
