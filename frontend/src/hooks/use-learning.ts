"use client";

import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { learningApi } from "@/api/modules/learning";

export function useMyLearning() {
  return useQuery({
    queryKey: ["my-learning"],
    queryFn: () => learningApi.myLearning(),
    staleTime: 30_000,
  });
}

export function useEnrollCourse() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (courseId: string) => learningApi.enroll(courseId),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["my-learning"] });
      qc.invalidateQueries({ queryKey: ["courses"] });
    },
  });
}

export function useCourseOutline(courseId: string | undefined) {
  return useQuery({
    queryKey: ["course-outline", courseId],
    queryFn: () => learningApi.outline(courseId!),
    enabled: !!courseId,
  });
}

export function useLesson(courseId: string | undefined, lessonId: string | undefined) {
  return useQuery({
    queryKey: ["lesson", courseId, lessonId],
    queryFn: () => learningApi.lesson(courseId!, lessonId!),
    enabled: !!courseId && !!lessonId,
  });
}

export function useCompleteLesson(courseId: string | undefined) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (lessonId: string) => learningApi.completeLesson(courseId!, lessonId),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["course-outline", courseId] });
      qc.invalidateQueries({ queryKey: ["my-learning"] });
      qc.invalidateQueries({ queryKey: ["lesson", courseId] });
    },
  });
}

export function useCourseAssessments(courseId: string | undefined) {
  return useQuery({
    queryKey: ["assessments", courseId],
    queryFn: () => learningApi.assessments(courseId!),
    enabled: !!courseId,
  });
}

export function useStartAttempt(courseId: string | undefined) {
  return useMutation({
    mutationFn: ({
      assessmentId,
      idempotencyKey,
    }: {
      assessmentId: string;
      idempotencyKey?: string;
    }) => learningApi.startAttempt(courseId!, assessmentId, idempotencyKey),
  });
}

export function useSubmitAttempt() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      attemptId,
      answers,
    }: {
      attemptId: string;
      answers: Record<string, unknown>;
      courseId?: string;
    }) => learningApi.submitAttempt(attemptId, answers),
    onSuccess: (_data, vars) => {
      if (vars.courseId) {
        qc.invalidateQueries({ queryKey: ["assessments", vars.courseId] });
        qc.invalidateQueries({ queryKey: ["course-outline", vars.courseId] });
        qc.invalidateQueries({ queryKey: ["my-learning"] });
      }
    },
  });
}
