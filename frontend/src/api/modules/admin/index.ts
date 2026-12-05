import apiClient from "../../client";
import type { Category } from "../categories";

export interface StaffCourse {
  id: string;
  slug: string;
  status: string;
  versionId: string;
  version: number;
  title: string;
  updatedAt: string;
}

export interface AdminOverview {
  totalUsers: number;
  activeUsers: number;
  totalCourses: number;
  pendingReview: number;
  publishedCourses: number;
  activeEnrollments: number;
  validCertificates: number;
  totalPayments: number;
  pendingPayments: number;
}

export const adminApi = {
  overview: async (): Promise<AdminOverview> => {
    const { data } = await apiClient.get<AdminOverview>("/staff/reports/overview");
    return data;
  },

  courses: async (params?: { status?: string }): Promise<StaffCourse[]> => {
    const { data } = await apiClient.get<StaffCourse[]>("/staff/courses");
    return params?.status ? data.filter((course) => course.status === params.status) : data;
  },

  pendingCourses: async (): Promise<StaffCourse[]> => {
    const { data } = await apiClient.get<StaffCourse[]>("/staff/courses");
    return data.filter((course) => course.status === "IN_REVIEW");
  },

  categories: async (): Promise<Category[]> => {
    const { data } = await apiClient.get<Category[]>("/categories");
    return data;
  },

  users: async (): Promise<unknown[]> => {
    const { data } = await apiClient.get<{ items: unknown[] }>("/staff/users");
    return data.items ?? [];
  },

  payments: async (params?: { status?: string; provider?: string; q?: string; page?: number; limit?: number }) => {
    const { data } = await apiClient.get("/staff/payments", { params });
    return data;
  },

  contributors: async () => {
    const { data } = await apiClient.get<{ items: unknown[] }>("/staff/contributors");
    return data.items ?? [];
  },

  rewards: async (): Promise<unknown[]> => {
    const { data } = await apiClient.get<{ items: unknown[] }>("/staff/rewards");
    return data.items ?? [];
  },
};
