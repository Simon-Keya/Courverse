"use client";

import Link from "next/link";
import { BookOpen, Loader2 } from "lucide-react";
import { useMyLearning } from "@/hooks/use-learning";

export default function MyLearningPage() {
  const { data, isLoading, isError, refetch } = useMyLearning();
  const list = data ?? [];

  return (
    <div className="container-page py-8">
      <h1 className="font-heading text-2xl font-bold text-text">My learning</h1>
      <p className="mt-1 text-text-secondary">
        Free courses you are enrolled in. Certificates are optional and separate.
      </p>

      {isLoading && (
        <div className="mt-10 flex items-center gap-2 text-text-secondary">
          <Loader2 className="h-4 w-4 animate-spin" /> Loading…
        </div>
      )}
      {isError && (
        <div className="mt-8">
          <p className="text-sm text-text-secondary">Could not load enrollments.</p>
          <button type="button" className="btn-primary mt-3" onClick={() => refetch()}>
            Retry
          </button>
        </div>
      )}
      {!isLoading && !isError && list.length === 0 && (
        <div className="mt-10 rounded-card border border-border bg-card p-10 text-center">
          <BookOpen className="mx-auto h-8 w-8 text-primary" />
          <p className="mt-3 font-medium text-text">No enrollments yet</p>
          <p className="mt-1 text-sm text-text-secondary">
            Browse free courses and enrol without paying.
          </p>
          <Link href="/courses" className="btn-primary mt-4 inline-flex">
            Browse courses
          </Link>
        </div>
      )}
      <div className="mt-6 grid gap-4 sm:grid-cols-2">
        {list.map((e) => (
          <Link
            key={e.enrollmentId}
            href={`/courses/${e.courseId}/learn`}
            className="card-surface block p-5 transition hover:border-primary/40"
          >
            <p className="font-medium text-text">{e.title}</p>
            <p className="mt-1 text-xs uppercase tracking-wide text-text-secondary">
              {e.status}
            </p>
            <div className="mt-3 h-2 overflow-hidden rounded-full bg-muted">
              <div
                className="h-full rounded-full bg-primary transition-all"
                style={{ width: `${Math.min(100, Math.max(0, e.progressPercent))}%` }}
              />
            </div>
            <p className="mt-2 text-xs text-text-secondary">
              Progress: {Math.round(e.progressPercent)}%
            </p>
          </Link>
        ))}
      </div>
    </div>
  );
}
