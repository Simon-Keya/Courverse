"use client";

import { FormEvent, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { categoriesApi } from "@/api/modules/categories";
import { staffCoursesApi, type CourseDraftInput } from "@/api/modules/staff-courses";

const initial: CourseDraftInput = { title: "", slug: "", shortDescription: "", description: "", difficulty: "BEGINNER", estimatedDurationMinutes: 0, learningOutcomes: [], prerequisites: [], categoryIds: [], certificateMode: "FREE", certificatePriceMinor: 0, certificateCurrency: "KES" };

export default function NewStaffCoursePage() {
  const [form, setForm] = useState(initial);
  const [outcomes, setOutcomes] = useState("");
  const router = useRouter();
  const qc = useQueryClient();
  const categories = useQuery({ queryKey: ["categories"], queryFn: () => categoriesApi.list() });
  const create = useMutation({ mutationFn: staffCoursesApi.create, onSuccess: async (result) => { await qc.invalidateQueries({ queryKey: ["staff-courses"] }); router.push(`/staff/courses/${result.id}`); } });
  function submit(event: FormEvent) { event.preventDefault(); create.mutate({ ...form, learningOutcomes: outcomes.split("\n").map((s) => s.trim()).filter(Boolean) }); }
  return <section className="mx-auto max-w-3xl"><p className="text-sm font-semibold uppercase tracking-wide text-primary">Course Studio</p><h1 className="mt-1 font-heading text-3xl font-bold text-text">Create a course</h1><p className="mt-2 text-sm text-text-secondary">Start with the course overview. You can add modules and structured lessons after saving.</p>
    <form onSubmit={submit} className="mt-7 space-y-5 rounded-card border border-border bg-card p-6">
      <Field label="Course title"><input required minLength={2} value={form.title} onChange={(e) => setForm({ ...form, title: e.target.value })} className="studio-input" placeholder="e.g. Foundations of Web Development" /></Field>
      <Field label="URL slug"><input value={form.slug} onChange={(e) => setForm({ ...form, slug: e.target.value })} className="studio-input" placeholder="foundations-of-web-development (generated from title if blank)" /></Field>
      <Field label="Short description"><textarea maxLength={280} value={form.shortDescription} onChange={(e) => setForm({ ...form, shortDescription: e.target.value })} className="studio-input min-h-20" /></Field>
      <Field label="Full description"><textarea required minLength={20} value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })} className="studio-input min-h-36" placeholder="Explain what learners will understand and be able to do." /></Field>
      <div className="grid gap-4 sm:grid-cols-2"><Field label="Difficulty"><select value={form.difficulty} onChange={(e) => setForm({ ...form, difficulty: e.target.value })} className="studio-input"><option value="BEGINNER">Beginner</option><option value="INTERMEDIATE">Intermediate</option><option value="ADVANCED">Advanced</option><option value="ALL_LEVELS">All levels</option></select></Field><Field label="Estimated duration (minutes)"><input type="number" min={0} max={100000} value={form.estimatedDurationMinutes} onChange={(e) => setForm({ ...form, estimatedDurationMinutes: Number(e.target.value) })} className="studio-input" /></Field></div>
      <Field label="Categories"><select multiple value={form.categoryIds} onChange={(e) => setForm({ ...form, categoryIds: Array.from(e.target.selectedOptions, (o) => o.value) })} className="studio-input min-h-28">{categories.data?.map((c: {id:string;name:string}) => <option key={c.id} value={c.id}>{c.name}</option>)}</select><span className="text-xs text-text-secondary">Use Ctrl or Command to select more than one category.</span></Field>
      <Field label="Learning outcomes (one per line)"><textarea value={outcomes} onChange={(e) => setOutcomes(e.target.value)} className="studio-input min-h-24" /></Field>
      <Field label="Certificate setting"><select value={form.certificateMode} onChange={(e) => setForm({ ...form, certificateMode: e.target.value as CourseDraftInput["certificateMode"], certificatePriceMinor: 0 })} className="studio-input"><option value="DISABLED">No certificate</option><option value="FREE">Free certificate</option><option value="PAID">Paid certificate (price configured in minor units)</option></select></Field>
      {form.certificateMode === "PAID" && <Field label="Certificate price (minor units)"><input required type="number" min={1} value={form.certificatePriceMinor} onChange={(e) => setForm({ ...form, certificatePriceMinor: Number(e.target.value) })} className="studio-input" /></Field>}
      {create.isError && <p role="alert" className="text-sm text-destructive">Could not create the course. Check the slug, category selections and your staff permissions.</p>}
      <div className="flex justify-end gap-3"><button type="button" onClick={() => router.back()} className="btn-secondary">Cancel</button><button disabled={create.isPending} className="btn-primary">{create.isPending ? "Creating…" : "Create draft"}</button></div>
    </form>
  </section>;
}
function Field({ label, children }: { label: string; children: React.ReactNode }) { return <label className="block space-y-1.5"><span className="text-sm font-medium text-text">{label}</span>{children}</label>; }
