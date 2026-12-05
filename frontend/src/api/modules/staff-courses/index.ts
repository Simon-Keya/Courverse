import apiClient from "@/api/client";

export type CourseStatus =
  | "DRAFT"
  | "IN_REVIEW"
  | "CHANGES_REQUESTED"
  | "APPROVED"
  | "PUBLISHED"
  | "ARCHIVED";

export interface StaffCourseSummary {
  id: string;
  slug: string;
  status: CourseStatus;
  versionId: string;
  version: number;
  title: string;
  updatedAt: string;
}

export interface ReviewQueueItem {
  id: string;
  slug: string;
  title: string;
  version: number;
  status: "IN_REVIEW";
  updatedAt: string;
}

export interface CourseModule {
  id: string;
  title: string;
  description?: string;
  sortOrder: number;
  isRequired: boolean;
  lessons: CourseLesson[];
}

export interface CourseLesson {
  id: string;
  slug: string;
  title: string;
  summary?: string;
  type: string;
  durationMinutes: number;
  sortOrder: number;
  isRequired: boolean;
  versionId?: string;
  content?: { schemaVersion: 1; blocks: Array<Record<string, unknown>> };
  resources?: Array<{ id: string; title: string; type: string; url?: string; assetId?: string | null }>;
}

export interface StaffCourseDetail {
  id: string;
  slug: string;
  status: CourseStatus;
  versionId: string;
  version: number;
  title: string;
  shortDescription: string;
  description: string;
  difficulty: string;
  thumbnailStorageKey: string;
  durationMinutes: number;
  learningOutcomes: string[];
  prerequisites: string[];
  certificateMode: "DISABLED" | "FREE" | "PAID";
  certificatePriceMinor: number;
  certificateCurrency: string;
  modules: CourseModule[];
  reviewHistory?: Array<{ action: string; message: string; createdAt: string }>;
}

export interface CourseStaffAssignment {
  userId: string;
  email: string;
  firstName: string;
  lastName: string;
  role: "AUTHOR" | "REVIEWER" | "MANAGER";
  assignedAt: string;
  assignedBy: string;
}

export interface AssignableStaffUser {
  id: string;
  email: string;
  firstName: string;
  lastName: string;
  role: string;
}

export interface CourseDraftInput {
  title: string;
  slug: string;
  shortDescription: string;
  description: string;
  difficulty: string;
  estimatedDurationMinutes: number;
  learningOutcomes: string[];
  prerequisites: string[];
  categoryIds?: string[];
  certificateMode: "DISABLED" | "FREE" | "PAID";
  certificatePriceMinor: number;
  certificateCurrency: string;
}

export const staffCoursesApi = {
  list: async () => (await apiClient.get<StaffCourseSummary[]>("/staff/courses")).data,
  get: async (id: string) => (await apiClient.get<StaffCourseDetail>(`/staff/courses/${id}`)).data,
  create: async (payload: CourseDraftInput) =>
    (await apiClient.post<{ id: string; versionId: string; status: CourseStatus }>("/staff/courses", payload)).data,
  update: async (id: string, payload: CourseDraftInput) =>
    (await apiClient.patch(`/staff/courses/${id}`, payload)).data,
  createVersion: async (id: string) =>
    (await apiClient.post(`/staff/courses/${id}/versions`, {})).data,
  addModule: async (courseId: string, payload: { title: string; description?: string; sortOrder: number; isRequired: boolean }) =>
    (await apiClient.post(`/staff/courses/${courseId}/modules`, payload)).data,
  updateModule: async (moduleId: string, payload: { title: string; description?: string; sortOrder: number; isRequired: boolean }) =>
    (await apiClient.patch(`/staff/modules/${moduleId}`, payload)).data,
  addLesson: async (moduleId: string, payload: Omit<CourseLesson, "id" | "content"> & { content: { schemaVersion: 1; blocks: Array<Record<string, unknown>> } }) =>
    (await apiClient.post(`/staff/modules/${moduleId}/lessons`, payload)).data,
  updateLesson: async (lessonId: string, payload: Omit<CourseLesson, "id">) =>
    (await apiClient.patch(`/staff/lessons/${lessonId}`, payload)).data,
  addLessonLink: async (lessonVersionId: string, payload: { title: string; url: string }) =>
    (await apiClient.post(`/staff/lesson-versions/${lessonVersionId}/resources`, payload)).data,
  submit: async (id: string) => (await apiClient.post(`/staff/courses/${id}/submit`, {})).data,
  reviewQueue: async () => (await apiClient.get<ReviewQueueItem[]>("/staff/review-queue")).data,
  requestChanges: async (id: string, message: string) =>
    (await apiClient.post(`/staff/courses/${id}/request-changes`, { message })).data,
  approve: async (id: string) => (await apiClient.post(`/staff/courses/${id}/approve`, {})).data,
  publish: async (id: string) => (await apiClient.post(`/staff/courses/${id}/publish`, {})).data,
  courseStaff: async (id: string) => (await apiClient.get<CourseStaffAssignment[]>(`/staff/courses/${id}/staff`)).data,
  assignableUsers: async (role: CourseStaffAssignment["role"], q = "") =>
    (await apiClient.get<AssignableStaffUser[]>("/staff/assignable-users", { params: { role, q } })).data,
  assignStaff: async (id: string, userId: string, role: CourseStaffAssignment["role"]) =>
    (await apiClient.post(`/staff/courses/${id}/staff`, { userId, role })).data,
  removeStaff: async (id: string, userId: string, role: CourseStaffAssignment["role"]) =>
    (await apiClient.delete(`/staff/courses/${id}/staff/${userId}/${role}`)).data,
  assetDownloadURL: async (assetId: string) => (await apiClient.get<{ downloadUrl: string }>(`/staff/assets/${assetId}/download-url`)).data.downloadUrl,
  uploadLessonAsset: async (courseId: string, lessonVersionId: string, file: File, title: string) => {
    const init = await apiClient.post<{ assetId: string; uploadUrl: string; method: "POST"; formFields: Record<string, string> }>(`/staff/courses/${courseId}/assets/upload-url`, { fileName: file.name, contentType: file.type, sizeBytes: file.size });
    const form = new FormData();
    Object.entries(init.data.formFields).forEach(([key, value]) => form.append(key, String(value)));
    form.append("file", file);
    const uploaded = await fetch(init.data.uploadUrl, { method: "POST", body: form });
    if (!uploaded.ok) throw new Error("The file could not be uploaded to storage");
    await apiClient.post(`/staff/courses/${courseId}/assets/${init.data.assetId}/complete`, {});
    return (await apiClient.post(`/staff/lesson-versions/${lessonVersionId}/assets`, { assetId: init.data.assetId, title })).data;
  },
};
