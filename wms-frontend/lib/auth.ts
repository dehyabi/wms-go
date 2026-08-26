import { create } from 'zustand';
import { persist } from 'zustand/middleware';

export type User = {
  id: string;
  email: string;
  full_name: string;
  role: string;
};

type AuthState = {
  accessToken: string | null;
  accessExpiresAt: string | null;
  user: User | null;
  setSession: (data: { accessToken: string; accessExpiresAt: string; user: User }) => void;
  clear: () => void;
};

export const useAuth = create<AuthState>()(
  persist(
    (set) => ({
      accessToken: null,
      accessExpiresAt: null,
      user: null,
      setSession: ({ accessToken, accessExpiresAt, user }) =>
        set({ accessToken, accessExpiresAt, user }),
      clear: () => set({ accessToken: null, accessExpiresAt: null, user: null }),
    }),
    {
      name: 'wms-auth',
      partialize: (s) => ({
        accessToken: s.accessToken,
        accessExpiresAt: s.accessExpiresAt,
        user: s.user,
      }),
    }
  )
);
