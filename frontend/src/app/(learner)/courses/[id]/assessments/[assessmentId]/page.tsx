"use client";

import { use, useMemo, useState } from "react";
import Link from "next/link";
import { ArrowLeft, CheckCircle2, Loader2 } from "lucide-react";
import {
  useCourseAssessments,
  useStartAttempt,
  useSubmitAttempt,
} from "@/hooks/use-learning";
import type { AttemptStart, Question } from "@/api/modules/learning";

function promptText(prompt: unknown): string {
  if (typeof prompt === "string") return prompt;
  if (prompt && typeof prompt === "object" && "text" in (prompt as object)) {
    return String((prompt as { text: unknown }).text);
  }
  try {
    return JSON.stringify(prompt);
  } catch {
    return "";
  }
}

function optionLabel(body: unknown): string {
  if (typeof body === "string") return body;
  if (body && typeof body === "object" && "text" in (body as object)) {
    return String((body as { text: unknown }).text);
  }
  try {
    return JSON.stringify(body);
  } catch {
    return "";
  }
}

export default function AssessmentPage({
  params,
}: {
  params: Promise<{ id: string; assessmentId: string }>;
}) {
  const { id: courseId, assessmentId } = use(params);
  const listQ = useCourseAssessments(courseId);
  const startMut = useStartAttempt(courseId);
  const submitMut = useSubmitAttempt();

  const meta = listQ.data?.find((a) => a.id === assessmentId);
  const [attempt, setAttempt] = useState<AttemptStart | null>(null);
  const [answers, setAnswers] = useState<Record<string, unknown>>({});
  const [result, setResult] = useState<{
    scorePercent?: number | null;
    passed?: boolean | null;
    status: string;
    showAnswers: boolean;
    results: Array<{
      questionId: string;
      correct?: boolean | null;
      awardedPoints?: number | null;
      explanation?: unknown;
    }>;
  } | null>(null);

  const questions = useMemo<Question[]>(() => attempt?.questions ?? [], [attempt?.questions]);

  const canSubmit = useMemo(() => {
    if (!attempt || result) return false;
    return questions.every((q) => answers[q.id] !== undefined && answers[q.id] !== null);
  }, [attempt, result, questions, answers]);

  async function onStart() {
    try {
      const data = await startMut.mutateAsync({
        assessmentId,
        idempotencyKey:
          typeof crypto !== "undefined" && crypto.randomUUID
            ? crypto.randomUUID()
            : undefined,
      });
      setAttempt(data);
      setAnswers({});
      setResult(null);
    } catch {
      /* handled by UI state */
    }
  }

  async function onSubmit() {
    if (!attempt) return;
    try {
      const data = await submitMut.mutateAsync({
        attemptId: attempt.attemptId,
        answers,
        courseId,
      });
      setResult({
        scorePercent: data.scorePercent,
        passed: data.passed,
        status: data.status,
        showAnswers: data.showAnswers,
        results: data.results,
      });
    } catch {
      /* ignore */
    }
  }

  function setSingle(qid: string, optionId: string) {
    setAnswers((prev) => ({ ...prev, [qid]: optionId }));
  }

  function toggleMulti(qid: string, optionId: string) {
    setAnswers((prev) => {
      const cur = Array.isArray(prev[qid]) ? [...(prev[qid] as string[])] : [];
      const idx = cur.indexOf(optionId);
      if (idx >= 0) cur.splice(idx, 1);
      else cur.push(optionId);
      return { ...prev, [qid]: cur };
    });
  }

  function setBool(qid: string, value: boolean) {
    setAnswers((prev) => ({ ...prev, [qid]: value }));
  }

  function setText(qid: string, value: string) {
    setAnswers((prev) => ({ ...prev, [qid]: value }));
  }

  if (listQ.isLoading) {
    return (
      <div className="container-page flex min-h-[40vh] items-center justify-center gap-2 text-text-secondary">
        <Loader2 className="h-4 w-4 animate-spin" /> Loading assessment…
      </div>
    );
  }

  return (
    <div className="container-page max-w-3xl py-8">
      <Link
        href={`/courses/${courseId}/learn`}
        className="inline-flex items-center gap-1 text-sm text-text-secondary hover:text-text"
      >
        <ArrowLeft className="h-4 w-4" /> Back to course
      </Link>

      <h1 className="font-heading mt-4 text-2xl font-bold text-text">
        {meta?.title ?? "Assessment"}
      </h1>
      {meta && (
        <p className="mt-1 text-sm text-text-secondary">
          Pass mark {meta.passingScorePercent}%
          {meta.maxAttempts != null ? ` · Max attempts ${meta.maxAttempts}` : ""}
          {meta.attemptCount > 0
            ? ` · Attempts used ${meta.attemptCount}`
            : ""}
          {meta.passed ? " · Passed" : ""}
        </p>
      )}

      {!attempt && (
        <div className="mt-8 rounded-card border border-border bg-card p-6">
          <p className="text-sm text-text-secondary">
            You can take this assessment as part of free learning. Results are
            stored on the server.
          </p>
          <button
            type="button"
            className="btn-primary mt-4"
            disabled={startMut.isPending}
            onClick={onStart}
          >
            {startMut.isPending ? (
              <span className="inline-flex items-center gap-2">
                <Loader2 className="h-4 w-4 animate-spin" /> Starting…
              </span>
            ) : (
              "Start attempt"
            )}
          </button>
          {startMut.isError && (
            <p className="mt-3 text-sm text-destructive">
              Could not start attempt. You may have reached the attempt limit.
            </p>
          )}
        </div>
      )}

      {attempt && !result && (
        <div className="mt-8 space-y-8">
          {questions.map((q, idx) => (
            <div key={q.id} className="rounded-card border border-border bg-card p-5">
              <p className="text-xs text-text-secondary">
                Question {idx + 1} · {q.points} pt{q.points === 1 ? "" : "s"} ·{" "}
                {q.type.replaceAll("_", " ")}
              </p>
              <p className="mt-2 font-medium text-text">{promptText(q.prompt)}</p>

              {(q.type === "SINGLE_CHOICE" || q.type === "TRUE_FALSE") && (
                <ul className="mt-4 space-y-2">
                  {q.type === "TRUE_FALSE" && q.options.length === 0 ? (
                    <>
                      {[true, false].map((v) => (
                        <li key={String(v)}>
                          <label className="flex cursor-pointer items-center gap-2 text-sm">
                            <input
                              type="radio"
                              name={q.id}
                              checked={answers[q.id] === v}
                              onChange={() => setBool(q.id, v)}
                            />
                            {v ? "True" : "False"}
                          </label>
                        </li>
                      ))}
                    </>
                  ) : (
                    q.options.map((o) => (
                      <li key={o.id}>
                        <label className="flex cursor-pointer items-center gap-2 text-sm">
                          <input
                            type="radio"
                            name={q.id}
                            checked={answers[q.id] === o.id}
                            onChange={() => setSingle(q.id, o.id)}
                          />
                          {optionLabel(o.body)}
                        </label>
                      </li>
                    ))
                  )}
                </ul>
              )}

              {q.type === "MULTI_SELECT" && (
                <ul className="mt-4 space-y-2">
                  {q.options.map((o) => {
                    const selected = Array.isArray(answers[q.id])
                      ? (answers[q.id] as string[]).includes(o.id)
                      : false;
                    return (
                      <li key={o.id}>
                        <label className="flex cursor-pointer items-center gap-2 text-sm">
                          <input
                            type="checkbox"
                            checked={selected}
                            onChange={() => toggleMulti(q.id, o.id)}
                          />
                          {optionLabel(o.body)}
                        </label>
                      </li>
                    );
                  })}
                </ul>
              )}

              {q.type === "SHORT_ANSWER" && (
                <textarea
                  className="mt-4 w-full rounded-md border border-border bg-background px-3 py-2 text-sm"
                  rows={3}
                  value={typeof answers[q.id] === "string" ? (answers[q.id] as string) : ""}
                  onChange={(e) => setText(q.id, e.target.value)}
                  placeholder="Your answer"
                />
              )}
            </div>
          ))}

          <button
            type="button"
            className="btn-primary"
            disabled={!canSubmit || submitMut.isPending}
            onClick={onSubmit}
          >
            {submitMut.isPending ? (
              <span className="inline-flex items-center gap-2">
                <Loader2 className="h-4 w-4 animate-spin" /> Submitting…
              </span>
            ) : (
              "Submit answers"
            )}
          </button>
          {submitMut.isError && (
            <p className="text-sm text-destructive">
              Submit failed. The attempt may have expired or already been submitted.
            </p>
          )}
        </div>
      )}

      {result && (
        <div className="mt-8 rounded-card border border-border bg-card p-6">
          <div className="flex items-center gap-2">
            {result.passed ? (
              <CheckCircle2 className="h-6 w-6 text-primary" />
            ) : null}
            <h2 className="font-heading text-xl font-semibold text-text">
              {result.status === "SUBMITTED"
                ? "Submitted — awaiting manual grading"
                : result.passed
                  ? "Passed"
                  : "Not passed"}
            </h2>
          </div>
          {result.scorePercent != null && (
            <p className="mt-2 text-text-secondary">
              Score: {Math.round(result.scorePercent)}%
            </p>
          )}
          {result.showAnswers && result.results.length > 0 && (
            <ul className="mt-4 space-y-2 text-sm">
              {result.results.map((r) => (
                <li key={r.questionId} className="rounded-md bg-muted/50 px-3 py-2">
                  <span className="text-text">
                    {r.correct === true
                      ? "Correct"
                      : r.correct === false
                        ? "Incorrect"
                        : "Pending review"}
                    {r.awardedPoints != null ? ` · ${r.awardedPoints} pts` : ""}
                  </span>
                </li>
              ))}
            </ul>
          )}
          <div className="mt-6 flex flex-wrap gap-3">
            <Link href={`/courses/${courseId}/learn`} className="btn-secondary">
              Back to course
            </Link>
            <button
              type="button"
              className="btn-primary"
              onClick={() => {
                setAttempt(null);
                setResult(null);
                setAnswers({});
              }}
            >
              Done
            </button>
          </div>
        </div>
      )}
    </div>
  );
}
