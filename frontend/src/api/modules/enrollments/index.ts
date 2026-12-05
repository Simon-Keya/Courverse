import { learningApi, type EnrollmentItem } from "@/api/modules/learning";

/** @deprecated Prefer learningApi — kept for existing hooks */
export interface Enrollment {
  id: string;
  userId?: string;
  courseId: string;
  status: string;
  progressPercentage: number;
  enrolledAt: string;
  lastAccessedAt?: string;
  course?: { id: string; title: string; slug?: string };
}

function mapItem(e: EnrollmentItem): Enrollment {
  return {
    id: e.enrollmentId,
    courseId: e.courseId,
    status: e.status.toLowerCase(),
    progressPercentage: e.progressPercent,
    enrolledAt: e.enrolledAt,
    lastAccessedAt: e.lastAccessedAt,
    course: { id: e.courseId, title: e.title, slug: e.slug },
  };
}

export const enrollmentsApi = {
  enroll: async (courseId: string): Promise<Enrollment> => {
    const data = await learningApi.enroll(courseId);
    return {
      id: data.enrollmentId as string,
      courseId: data.courseId as string,
      status: String(data.status ?? "active").toLowerCase(),
      progressPercentage: 0,
      enrolledAt: new Date().toISOString(),
      course: {
        id: data.courseId as string,
        title: data.title as string,
        slug: data.slug as string,
      },
    };
  },

  myEnrollments: async (): Promise<Enrollment[]> => {
    const list = await learningApi.myLearning();
    return list.map(mapItem);
  },

  getOne: async (courseId: string): Promise<Enrollment | null> => {
    try {
      const list = await learningApi.myLearning();
      const found = list.find((e) => e.courseId === courseId);
      return found ? mapItem(found) : null;
    } catch {
      return null;
    }
  },
};
