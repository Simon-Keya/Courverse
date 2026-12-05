"use client";

import { useEffect } from "react";
import { authApi } from "@/api/modules/auth";
import { useAuthStore } from "@/store/auth.store";

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const setUser = useAuthStore((s) => s.setUser);
  const logout = useAuthStore((s) => s.logout);
  const setRestoring = useAuthStore((s) => s.setRestoring);

  useEffect(() => {
    let active = true;
    const restoreSession = async () => {
      try {
        await useAuthStore.persist.rehydrate();
      } catch {
        // A missing or unavailable localStorage hint must not block server auth.
      }

      try {
        const user = await authApi.me();
        if (active) setUser(user);
      } catch {
        if (active) logout();
      } finally {
        if (active) setRestoring(false);
      }
    };

    void restoreSession();
    return () => {
      active = false;
    };
  }, [setUser, logout, setRestoring]);

  return <>{children}</>;
}
