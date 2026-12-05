import { apiClient } from "@/api/client";

export interface EnrollmentItem {
  enrollmentId: string;
  courseId: string;
  courseVersionId: string;
  status: string;
  title: string;
  slug: string;
  enrolledAt: string;
  lastAccessedAt: string;
  progressPercent: number;
}

export interface LessonOutlineItem {
  id: string;
  slug: string;
  title: string;
  type: string;
  sortOrder: number;
  isRequired: boolean;
  estimatedMinutes: number;
  progressStatus: string;
  completedAt?: string | null;
}

export interface ModuleOutline {
  id: string;
  title: string;
  sortOrder: number;
  isRequired: boolean;
  lessons: LessonOutlineItem[];
}

export interface CourseOutline {
  courseId: string;
  courseVersionId: string;
  title: string;
  slug: string;
  status: string;
  enrollmentId: string;
  progressPercent: number;
  completed: boolean;
  modules: ModuleOutline[];
}

export interface LessonResource {
  id: string;
  type: string;
  title: string;
  mimeType?: string;
  sizeBytes?: number | null;
  externalUrl?: string | null;
  assetId?: string | null;
}

export interface LessonDetail {
  id: string;
  moduleId: string;
  versionId: string;
  title: string;
  summary: string;
  type: string;
  content: unknown;
  estimatedMinutes: number;
  isRequired: boolean;
  progressStatus: string;
  resources: LessonResource[];
  prevLessonId?: string | null;
  nextLessonId?: string | null;
}

export interface AssessmentSummary {
  id: string;
  code: string;
  title: string;
  versionId: string;
  isRequired: boolean;
  passingScorePercent: number;
  maxAttempts?: number | null;
  timeLimitSeconds?: number | null;
  attemptCount: number;
  bestScorePercent?: number | null;
  passed: boolean;
}

export interface QuestionOption {
  id: string;
  body: unknown;
  sortOrder: number;
}

export interface Question {
  id: string;
  type: string;
  prompt: unknown;
  points: number;
  sortOrder: number;
  options: QuestionOption[];
}

export interface AttemptStart {
  attemptId: string;
  status: string;
  attemptNumber: number;
  startedAt: string;
  questions: Question[];
}

export interface SubmitResult {
  attemptId: string;
  status: string;
  scorePercent?: number | null;
  passed?: boolean | null;
  showAnswers: boolean;
  results: Array<{
    questionId: string;
    response: unknown;
    awardedPoints?: number | null;
    correct?: boolean | null;
    explanation?: unknown;
  }>;
}

export const learningApi = {
  myLearning: async (): Promise<EnrollmentItem[]> => {
    const { data } = await apiClient.get<{ enrollments: EnrollmentItem[] }>("/my-learning");
    return data.enrollments ?? [];
  },

  enroll: async (courseId: string) => {
    const { data } = await apiClient.post(`/courses/${courseId}/enroll`);
    return data;
  },

  withdraw: async (courseId: string) => {
    const { data } = await apiClient.delete(`/courses/${courseId}/enrollment`);
    return data;
  },

  outline: async (courseId: string): Promise<CourseOutline> => {
    const { data } = await apiClient.get<CourseOutline>(`/courses/${courseId}/learn`);
    return data;
  },

  lesson: async (courseId: string, lessonId: string): Promise<LessonDetail> => {
    const { data } = await apiClient.get<LessonDetail>(
      `/courses/${courseId}/lessons/${lessonId}`,
    );
    return data;
  },

  completeLesson: async (courseId: string, lessonId: string) => {
    const { data } = await apiClient.post(
      `/courses/${courseId}/lessons/${lessonId}/complete`,
    );
    return data as { lessonId: string; status: string; courseCompleted: boolean };
  },

  assessments: async (courseId: string): Promise<AssessmentSummary[]> => {
    const { data } = await apiClient.get<{ assessments: AssessmentSummary[] }>(
      `/courses/${courseId}/assessments`,
    );
    return data.assessments ?? [];
  },

  startAttempt: async (
    courseId: string,
    assessmentId: string,
    idempotencyKey?: string,
  ): Promise<AttemptStart> => {
    const { data } = await apiClient.post<AttemptStart>(
      `/courses/${courseId}/assessments/${assessmentId}/attempts`,
      { idempotencyKey },
    );
    return data;
  },

  submitAttempt: async (
    attemptId: string,
    answers: Record<string, unknown>,
  ): Promise<SubmitResult> => {
    const { data } = await apiClient.post<SubmitResult>(
      `/assessment-attempts/${attemptId}/submit`,
      { answers },
    );
    return data;
  },

  learnerAssetDownloadUrl: async (assetId: string): Promise<string> => {
    const { data } = await apiClient.get<{ downloadUrl: string }>(
      `/learner/assets/${assetId}/download-url`,
    );
    return data.downloadUrl;
  },
};
