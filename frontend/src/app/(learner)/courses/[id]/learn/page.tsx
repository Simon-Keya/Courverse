"use client";

import { use, useEffect, useMemo, useState } from "react";
import Link from "next/link";
import {
  BookOpen,
  CheckCircle2,
  ChevronLeft,
  ChevronRight,
  ClipboardList,
  Download,
  Loader2,
  Menu,
  X,
} from "lucide-react";
import ReactMarkdown from "react-markdown";
import remarkGfm from "remark-gfm";
import {
  useCompleteLesson,
  useCourseAssessments,
  useCourseOutline,
  useLesson,
} from "@/hooks/use-learning";
import { learningApi } from "@/api/modules/learning";

function extractTextContent(content: unknown): string {
  if (content == null) return "";
  if (typeof content === "string") return content;
  if (typeof content === "object") {
    const c = content as { schemaVersion?: number; blocks?: Array<{ type?: string; text?: string; content?: string }> };
    if (Array.isArray(c.blocks)) {
      return c.blocks
        .map((b) => b.text || b.content || "")
        .filter(Boolean)
        .join("\n\n");
    }
    try {
      return JSON.stringify(content, null, 2);
    } catch {
      return "";
    }
  }
  return String(content);
}

export default function LearnPage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id: courseId } = use(params);
  const outlineQ = useCourseOutline(courseId);
  const assessmentsQ = useCourseAssessments(courseId);
  const completeMut = useCompleteLesson(courseId);

  const flatLessons = useMemo(() => {
    const modules = outlineQ.data?.modules ?? [];
    return modules.flatMap((m) =>
      m.lessons.map((l) => ({ ...l, moduleTitle: m.title })),
    );
  }, [outlineQ.data]);

  const [activeId, setActiveId] = useState<string | null>(null);
  const [sidebarOpen, setSidebarOpen] = useState(false);

  useEffect(() => {
    if (!flatLessons.length) return;
    if (activeId && flatLessons.some((l) => l.id === activeId)) return;
    const inProgress = flatLessons.find((l) => l.progressStatus === "IN_PROGRESS");
    const notStarted = flatLessons.find((l) => l.progressStatus !== "COMPLETED");
    setActiveId(inProgress?.id ?? notStarted?.id ?? flatLessons[0].id);
  }, [flatLessons, activeId]);

  const lessonQ = useLesson(courseId, activeId ?? undefined);
  const activeLesson = flatLessons.find((l) => l.id === activeId) ?? null;
  const activeIndex = flatLessons.findIndex((l) => l.id === activeId);

  const markdown = extractTextContent(lessonQ.data?.content);

  async function onComplete() {
    if (!activeId) return;
    try {
      await completeMut.mutateAsync(activeId);
    } catch {
      /* toast optional */
    }
  }

  async function downloadResource(assetId: string) {
    try {
      const url = await learningApi.learnerAssetDownloadUrl(assetId);
      window.open(url, "_blank", "noopener,noreferrer");
    } catch {
      /* ignore */
    }
  }

  if (outlineQ.isLoading) {
    return (
      <div className="flex min-h-[50vh] items-center justify-center gap-2 text-text-secondary">
        <Loader2 className="h-5 w-5 animate-spin" /> Loading course…
      </div>
    );
  }

  if (outlineQ.isError || !outlineQ.data) {
    return (
      <div className="container-page py-12 text-center">
        <p className="text-text-secondary">
          You need an active enrolment to access this course.
        </p>
        <Link href="/courses" className="btn-primary mt-4 inline-flex">
          Browse courses
        </Link>
      </div>
    );
  }

  const outline = outlineQ.data;

  return (
    <div className="flex min-h-[calc(100vh-4rem)] flex-col lg:flex-row">
      {/* Mobile sidebar toggle */}
      <div className="flex items-center justify-between border-b border-border px-4 py-3 lg:hidden">
        <button
          type="button"
          className="inline-flex items-center gap-2 text-sm text-text"
          onClick={() => setSidebarOpen(true)}
        >
          <Menu className="h-4 w-4" /> Contents
        </button>
        <span className="text-xs text-text-secondary">
          {Math.round(outline.progressPercent)}% complete
        </span>
      </div>

      {/* Sidebar */}
      <aside
        className={`fixed inset-y-0 left-0 z-40 w-80 max-w-[85vw] overflow-y-auto border-r border-border bg-card p-4 transition lg:static lg:z-0 lg:block lg:max-w-none ${
          sidebarOpen ? "translate-x-0" : "-translate-x-full lg:translate-x-0"
        }`}
      >
        <div className="mb-4 flex items-start justify-between gap-2">
          <div>
            <p className="font-heading text-sm font-semibold text-text">{outline.title}</p>
            <p className="mt-1 text-xs text-text-secondary">
              {Math.round(outline.progressPercent)}% ·{" "}
              {outline.completed ? "Completed" : "In progress"}
            </p>
          </div>
          <button
            type="button"
            className="lg:hidden"
            onClick={() => setSidebarOpen(false)}
            aria-label="Close"
          >
            <X className="h-4 w-4" />
          </button>
        </div>

        <div className="mb-4 h-1.5 overflow-hidden rounded-full bg-muted">
          <div
            className="h-full rounded-full bg-primary"
            style={{ width: `${Math.min(100, outline.progressPercent)}%` }}
          />
        </div>

        {outline.modules.map((m) => (
          <div key={m.id} className="mb-4">
            <p className="mb-1 text-xs font-semibold uppercase tracking-wide text-text-secondary">
              {m.title}
            </p>
            <ul className="space-y-1">
              {m.lessons.map((l) => {
                const done = l.progressStatus === "COMPLETED";
                const active = l.id === activeId;
                return (
                  <li key={l.id}>
                    <button
                      type="button"
                      onClick={() => {
                        setActiveId(l.id);
                        setSidebarOpen(false);
                      }}
                      className={`flex w-full items-start gap-2 rounded-md px-2 py-1.5 text-left text-sm ${
                        active
                          ? "bg-primary/10 text-primary"
                          : "text-text hover:bg-muted"
                      }`}
                    >
                      {done ? (
                        <CheckCircle2 className="mt-0.5 h-4 w-4 shrink-0 text-primary" />
                      ) : (
                        <BookOpen className="mt-0.5 h-4 w-4 shrink-0 opacity-50" />
                      )}
                      <span>{l.title}</span>
                    </button>
                  </li>
                );
              })}
            </ul>
          </div>
        ))}

        {(assessmentsQ.data?.length ?? 0) > 0 && (
          <div className="mt-6 border-t border-border pt-4">
            <p className="mb-2 text-xs font-semibold uppercase tracking-wide text-text-secondary">
              Assessments
            </p>
            <ul className="space-y-1">
              {assessmentsQ.data!.map((a) => (
                <li key={a.id}>
                  <Link
                    href={`/courses/${courseId}/assessments/${a.id}`}
                    className="flex items-center gap-2 rounded-md px-2 py-1.5 text-sm text-text hover:bg-muted"
                  >
                    <ClipboardList className="h-4 w-4 shrink-0 opacity-60" />
                    <span className="flex-1">{a.title}</span>
                    {a.passed && (
                      <CheckCircle2 className="h-3.5 w-3.5 text-primary" />
                    )}
                  </Link>
                </li>
              ))}
            </ul>
          </div>
        )}
      </aside>

      {sidebarOpen && (
        <button
          type="button"
          className="fixed inset-0 z-30 bg-black/40 lg:hidden"
          aria-label="Close sidebar"
          onClick={() => setSidebarOpen(false)}
        />
      )}

      {/* Main content */}
      <main className="flex-1 overflow-y-auto px-4 py-6 sm:px-8">
        {lessonQ.isLoading && (
          <div className="flex items-center gap-2 text-text-secondary">
            <Loader2 className="h-4 w-4 animate-spin" /> Loading lesson…
          </div>
        )}
        {lessonQ.isError && (
          <p className="text-sm text-text-secondary">Could not load this lesson.</p>
        )}
        {lessonQ.data && (
          <>
            <p className="text-xs uppercase tracking-wide text-text-secondary">
              {activeLesson?.moduleTitle}
            </p>
            <h1 className="font-heading mt-1 text-2xl font-bold text-text">
              {lessonQ.data.title}
            </h1>
            {lessonQ.data.summary && (
              <p className="mt-2 text-text-secondary">{lessonQ.data.summary}</p>
            )}

            <article className="prose prose-neutral mt-6 max-w-3xl dark:prose-invert">
              <ReactMarkdown remarkPlugins={[remarkGfm]}>{markdown}</ReactMarkdown>
            </article>

            {(lessonQ.data.resources?.length ?? 0) > 0 && (
              <div className="mt-8 max-w-3xl">
                <h2 className="text-sm font-semibold text-text">Resources</h2>
                <ul className="mt-2 space-y-2">
                  {lessonQ.data.resources.map((r) => (
                    <li
                      key={r.id}
                      className="flex items-center justify-between gap-3 rounded-md border border-border px-3 py-2 text-sm"
                    >
                      <span className="text-text">{r.title}</span>
                      {r.externalUrl ? (
                        <a
                          href={r.externalUrl}
                          target="_blank"
                          rel="noopener noreferrer"
                          className="text-primary hover:underline"
                        >
                          Open
                        </a>
                      ) : r.assetId ? (
                        <button
                          type="button"
                          className="inline-flex items-center gap-1 text-primary"
                          onClick={() => downloadResource(r.assetId!)}
                        >
                          <Download className="h-3.5 w-3.5" /> Download
                        </button>
                      ) : null}
                    </li>
                  ))}
                </ul>
              </div>
            )}

            <div className="mt-10 flex max-w-3xl flex-wrap items-center gap-3 border-t border-border pt-6">
              <button
                type="button"
                className="btn-secondary inline-flex items-center gap-1"
                disabled={activeIndex <= 0}
                onClick={() =>
                  activeIndex > 0 && setActiveId(flatLessons[activeIndex - 1].id)
                }
              >
                <ChevronLeft className="h-4 w-4" /> Previous
              </button>
              <button
                type="button"
                className="btn-primary inline-flex items-center gap-1"
                disabled={
                  completeMut.isPending ||
                  lessonQ.data.progressStatus === "COMPLETED"
                }
                onClick={onComplete}
              >
                {lessonQ.data.progressStatus === "COMPLETED" ? (
                  <>
                    <CheckCircle2 className="h-4 w-4" /> Completed
                  </>
                ) : completeMut.isPending ? (
                  <>
                    <Loader2 className="h-4 w-4 animate-spin" /> Saving…
                  </>
                ) : (
                  "Mark complete"
                )}
              </button>
              <button
                type="button"
                className="btn-secondary inline-flex items-center gap-1"
                disabled={activeIndex < 0 || activeIndex >= flatLessons.length - 1}
                onClick={() =>
                  activeIndex >= 0 &&
                  activeIndex < flatLessons.length - 1 &&
                  setActiveId(flatLessons[activeIndex + 1].id)
                }
              >
                Next <ChevronRight className="h-4 w-4" />
              </button>
            </div>
          </>
        )}
      </main>
    </div>
  );
}
