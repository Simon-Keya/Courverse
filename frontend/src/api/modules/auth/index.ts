import apiClient from "../../client";

export type AppRole =
  | "learner"
  | "publisher" // Deprecated legacy role; route redirects to the supported staff/course experience.
  | "course_author"
  | "course_reviewer"
  | "support"
  | "admin"
  | "super_admin";

export interface LoginPayload {
  email: string;
  password: string;
}

export interface SignupPayload {
  username: string;
  email: string;
  password: string;
  firstName?: string;
  lastName?: string;
}

export interface AuthUser {
  id: string;
  username: string;
  email: string;
  role: AppRole;
  firstName?: string;
  lastName?: string;
}

export interface AuthResponse {
  user: AuthUser;
  authenticated: true;
}

export interface RegistrationResponse {
  message: string;
  verification_required: true;
}

export const authApi = {
  login: async (payload: LoginPayload): Promise<AuthResponse> => {
    const { data } = await apiClient.post<AuthResponse>("/auth/login", payload);
    return data;
  },

  signup: async (payload: SignupPayload): Promise<RegistrationResponse> => {
    const { data } = await apiClient.post<RegistrationResponse>("/auth/register", payload);
    return data;
  },

  refresh: async (): Promise<AuthResponse> => {
    const { data } = await apiClient.post<AuthResponse>("/auth/refresh");
    return data;
  },

  verifyEmail: async (token: string): Promise<{ message: string }> => {
    const { data } = await apiClient.post<{ message: string }>("/auth/verify-email", { token });
    return data;
  },

  profile: async (): Promise<AuthUser> => {
    const { data } = await apiClient.get<AuthUser>("/auth/profile");
    return data;
  },

  me: async (): Promise<AuthUser> => {
    const { data } = await apiClient.get<AuthUser>("/auth/me");
    return data;
  },

  logout: async (): Promise<void> => {
    await apiClient.post("/auth/logout");
  },
};
