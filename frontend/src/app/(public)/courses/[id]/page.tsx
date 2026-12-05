"use client";

import { use } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useQuery } from "@tanstack/react-query";
import { BookOpen, Loader2 } from "lucide-react";
import { apiClient } from "@/api/client";
import { useEnrollCourse, useMyLearning } from "@/hooks/use-learning";

interface PublicCourse {
  id?: string;
  courseId?: string;
  slug?: string;
  title?: string;
  shortDescription?: string;
  description?: string;
  difficulty?: string;
  estimatedDurationMinutes?: number;
  certificateMode?: string;
  certificatePriceMinor?: number;
  certificateCurrency?: string;
}

async function fetchPublicCourse(key: string): Promise<PublicCourse> {
  const { data } = await apiClient.get(`/courses/${encodeURIComponent(key)}`);
  return data as PublicCourse;
}

export default function PublicCourseDetailPage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = use(params);
  const router = useRouter();
  const courseQ = useQuery({
    queryKey: ["public-course", id],
    queryFn: () => fetchPublicCourse(id),
  });
  const myQ = useMyLearning();
  const enrollMut = useEnrollCourse();

  const course = courseQ.data;
  const courseId = course?.id || course?.courseId || id;
  const enrolled = (myQ.data ?? []).some((e) => e.courseId === courseId);

  async function onEnroll() {
    try {
      await enrollMut.mutateAsync(courseId);
      router.push(`/courses/${courseId}/learn`);
    } catch {
      /* show inline error via mutation state */
    }
  }

  if (courseQ.isLoading) {
    return (
      <div className="container-page flex min-h-[40vh] items-center justify-center gap-2 text-text-secondary">
        <Loader2 className="h-4 w-4 animate-spin" /> Loading course…
      </div>
    );
  }

  if (courseQ.isError || !course) {
    return (
      <div className="container-page py-16 text-center">
        <p className="text-text-secondary">Course not found or not published.</p>
        <Link href="/courses" className="btn-primary mt-4 inline-flex">
          Browse courses
        </Link>
      </div>
    );
  }

  return (
    <div className="container-page max-w-3xl py-10">
      <p className="text-xs uppercase tracking-wide text-text-secondary">
        {course.difficulty || "Course"}
        {course.estimatedDurationMinutes
          ? ` · ${course.estimatedDurationMinutes} min`
          : ""}
      </p>
      <h1 className="font-heading mt-2 text-3xl font-bold text-text">
        {course.title || "Course"}
      </h1>
      {course.shortDescription && (
        <p className="mt-3 text-lg text-text-secondary">{course.shortDescription}</p>
      )}
      {course.description && (
        <div className="prose prose-neutral mt-6 max-w-none dark:prose-invert">
          <p>{course.description}</p>
        </div>
      )}

      <div className="mt-8 rounded-card border border-border bg-card p-5">
        <div className="flex items-start gap-3">
          <BookOpen className="mt-0.5 h-5 w-5 text-primary" />
          <div>
            <p className="font-medium text-text">Free learning</p>
            <p className="mt-1 text-sm text-text-secondary">
              Enrol and study at no cost. Certificates are optional
              {course.certificateMode === "PAID"
                ? ` (paid certificate available via Stripe${
                    course.certificatePriceMinor
                      ? ` — ${(course.certificatePriceMinor / 100).toFixed(2)} ${course.certificateCurrency || ""}`
                      : ""
                  })`
                : course.certificateMode === "FREE"
                  ? " (free certificate after completion)"
                  : ""}
              .
            </p>
          </div>
        </div>
        <div className="mt-5 flex flex-wrap gap-3">
          {enrolled ? (
            <Link href={`/courses/${courseId}/learn`} className="btn-primary">
              Continue learning
            </Link>
          ) : (
            <button
              type="button"
              className="btn-primary"
              disabled={enrollMut.isPending}
              onClick={onEnroll}
            >
              {enrollMut.isPending ? (
                <span className="inline-flex items-center gap-2">
                  <Loader2 className="h-4 w-4 animate-spin" /> Enrolling…
                </span>
              ) : (
                "Enrol free"
              )}
            </button>
          )}
          <Link href="/courses" className="btn-secondary">
            Back to catalogue
          </Link>
        </div>
        {enrollMut.isError && (
          <p className="mt-3 text-sm text-destructive">
            Could not enrol. Sign in with a learner account and try again.
          </p>
        )}
      </div>
    </div>
  );
}
