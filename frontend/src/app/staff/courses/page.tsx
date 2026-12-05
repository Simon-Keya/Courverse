"use client";

import Link from "next/link";
import { useQuery } from "@tanstack/react-query";
import { Loader2, Plus, BookOpen } from "lucide-react";
import { staffCoursesApi } from "@/api/modules/staff-courses";

const statusLabel: Record<string, string> = { DRAFT: "Draft", IN_REVIEW: "In review", CHANGES_REQUESTED: "Changes requested", APPROVED: "Approved", PUBLISHED: "Published", ARCHIVED: "Archived" };

export default function StaffCoursesPage() {
  const query = useQuery({ queryKey: ["staff-courses"], queryFn: staffCoursesApi.list });
  return (
    <section>
      <div className="flex flex-wrap items-end justify-between gap-4">
        <div><p className="text-sm font-semibold uppercase tracking-wide text-primary">Course Studio</p><h1 className="mt-1 font-heading text-3xl font-bold text-text">Your courses</h1><p className="mt-2 text-sm text-text-secondary">Create structured, reading-first courses and manage their review lifecycle.</p></div>
        <Link href="/staff/courses/new" className="btn-primary inline-flex items-center gap-2"><Plus className="h-4 w-4" /> Create course</Link>
      </div>
      {query.isLoading && <div className="mt-10 flex items-center gap-2 text-text-secondary"><Loader2 className="h-4 w-4 animate-spin" /> Loading courses…</div>}
      {query.isError && <div className="mt-8 rounded-card border border-border bg-card p-5 text-sm">Could not load your courses. <button className="font-semibold text-primary" onClick={() => query.refetch()}>Retry</button></div>}
      {!query.isLoading && !query.isError && (query.data?.length ?? 0) === 0 && <div className="mt-8 rounded-card border border-dashed border-border bg-card p-10 text-center"><BookOpen className="mx-auto h-8 w-8 text-text-secondary"/><h2 className="mt-3 font-semibold text-text">No assigned courses yet</h2><p className="mt-1 text-sm text-text-secondary">Create your first course draft to begin building its curriculum.</p></div>}
      <div className="mt-7 grid gap-3">{query.data?.map((course) => <Link key={`${course.id}-${course.versionId}`} href={`/staff/courses/${course.id}`} className="rounded-card border border-border bg-card p-5 transition hover:border-primary/40 hover:shadow-sm"><div className="flex flex-wrap items-center justify-between gap-3"><div><h2 className="font-semibold text-text">{course.title}</h2><p className="mt-1 text-xs text-text-secondary">/{course.slug} · Version {course.version}</p></div><span className="rounded-full bg-background-secondary px-3 py-1 text-xs font-medium text-text-secondary">{statusLabel[course.status] ?? course.status}</span></div></Link>)}</div>
    </section>
  );
}
