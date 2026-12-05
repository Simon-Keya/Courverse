"use client";

import { create } from "zustand";
import { persist } from "zustand/middleware";
import type { AuthUser } from "@/api/modules/auth";

interface AuthState {
  user: AuthUser | null;
  isAuthenticated: boolean;
  /** True until the persisted hint is restored and the server session is checked. */
  isRestoring: boolean;
  setAuth: (user: AuthUser) => void;
  setUser: (user: AuthUser) => void;
  setRestoring: (restoring: boolean) => void;
  logout: () => void;
}

export const useAuthStore = create<AuthState>()(
  persist(
    (set) => ({
      user: null,
      isAuthenticated: false,
      isRestoring: true,
      setAuth: (user) => set({ user, isAuthenticated: true }),
      setUser: (user) => set({ user, isAuthenticated: true }),
      setRestoring: (isRestoring) => set({ isRestoring }),
      logout: () => set({ user: null, isAuthenticated: false }),
    }),
    {
      name: "courverse-auth",
      partialize: (state) => ({
        user: state.user,
        isAuthenticated: state.isAuthenticated,
      }),
      // Defer localStorage access until the client effect to keep SSR and the
      // first browser render consistent. The API session remains authoritative.
      skipHydration: true,
    },
  ),
);
