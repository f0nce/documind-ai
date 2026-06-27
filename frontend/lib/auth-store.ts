"use client";

import { create } from "zustand";

type AuthState = {
  token: string | null;
  setToken: (token: string, refreshToken?: string) => void;
  logout: () => void;
};

export const useAuthStore = create<AuthState>((set) => ({
  token: typeof window === "undefined" ? null : localStorage.getItem("documind_token"),
  setToken: (token, refreshToken) => {
    localStorage.setItem("documind_token", token);
    if (refreshToken) localStorage.setItem("documind_refresh_token", refreshToken);
    set({ token });
  },
  logout: () => {
    localStorage.removeItem("documind_token");
    localStorage.removeItem("documind_refresh_token");
    set({ token: null });
  }
}));
