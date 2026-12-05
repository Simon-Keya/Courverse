import axios, {
  AxiosError,
  AxiosInstance,
  InternalAxiosRequestConfig,
} from "axios";
import { env } from "@/config/env";

export interface ApiError {
  message: string;
  status?: number;
  original?: unknown;
}

const baseURL = env.apiUrl || undefined;

export const apiClient: AxiosInstance = axios.create({
  baseURL,
  withCredentials: true,
  headers: { "Content-Type": "application/json" },
  timeout: 15000,
});

async function refreshSession(): Promise<boolean> {
  try {
    // The Go API rotates the opaque refresh token from its HttpOnly cv_refresh cookie.
    await axios.post(`${baseURL}/auth/refresh`, undefined, {
      withCredentials: true,
      timeout: 15000,
    });
    return true;
  } catch {
    return false;
  }
}

let refreshPromise: Promise<boolean> | null = null;

function hardLogout() {
  if (typeof window === "undefined") return;
  try {
    localStorage.removeItem("courverse-auth");
    sessionStorage.removeItem("courverse-auth");
  } catch {
    // Storage may be unavailable; the server cookie remains authoritative.
  }
  if (!window.location.pathname.startsWith("/login")) {
    window.location.href = `/login?callbackUrl=${encodeURIComponent(window.location.pathname)}`;
  }
}

apiClient.interceptors.request.use(
  (config: InternalAxiosRequestConfig) => {
    if (!config.baseURL && typeof window !== "undefined") {
      return Promise.reject({
        message: "API URL is not configured. Set NEXT_PUBLIC_API_URL for this deployment.",
        status: 0,
      } satisfies ApiError);
    }
    return config;
  },
  (error) => Promise.reject(error),
);

apiClient.interceptors.response.use(
  (response) => response,
  async (error: AxiosError<{ message?: string | string[]; error?: { message?: string } }>) => {
    const status = error.response?.status;
    const original = error.config as (InternalAxiosRequestConfig & { _retry?: boolean }) | undefined;
    const url = original?.url ?? "";
    const isAuthRequest =
      url.includes("/auth/login") ||
      url.includes("/auth/register") ||
      url.includes("/auth/signup") ||
      url.includes("/auth/refresh") ||
      url.includes("/auth/verify-email") ||
      url.includes("/auth/me") ||
      url.includes("/auth/profile");

    if (status === 401 && original && !original._retry && !isAuthRequest && typeof window !== "undefined") {
      original._retry = true;
      if (!refreshPromise) {
        refreshPromise = refreshSession().finally(() => {
          refreshPromise = null;
        });
      }
      if (await refreshPromise) {
        return apiClient(original);
      }
      hardLogout();
    }

    const raw =
      error.response?.data?.error?.message ??
      error.response?.data?.message ??
      error.message ??
      "Something went wrong";
    const message = Array.isArray(raw) ? raw.join(", ") : raw;
    const normalized: ApiError = { message, status, original: error };
    return Promise.reject(normalized);
  },
);

export default apiClient;
