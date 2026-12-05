"use client";

import Link from "next/link";
import { FormEvent, useEffect, useState } from "react";
import { useParams, useRouter } from "next/navigation";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { staffCoursesApi, type CourseLesson, type StaffCourseDetail } from "@/api/modules/staff-courses";
import StaffAssignmentPanel from "./staff-assignment-panel";
import { useAuthStore } from "@/store/auth.store";

export default function StaffCourseEditorPage() {
  const params = useParams<{ courseID: string }>();
  const id = params.courseID;
  const router = useRouter();
  const role = useAuthStore((state) => state.user?.role);
  const qc = useQueryClient();
  const query = useQuery({ queryKey: ["staff-course", id], queryFn: () => staffCoursesApi.get(id) });
  const [moduleTitle, setModuleTitle] = useState("");
  const [lessonTitle, setLessonTitle] = useState("");
  const [lessonText, setLessonText] = useState("");
  const [overview, setOverview] = useState({ title: "", slug: "", shortDescription: "", description: "", difficulty: "BEGINNER", estimatedDurationMinutes: 0, certificateMode: "FREE" as StaffCourseDetail["certificateMode"], certificatePriceMinor: 0, certificateCurrency: "KES" });
  const refresh = () => qc.invalidateQueries({ queryKey: ["staff-course", id] });
  useEffect(() => {
    if (!query.data) return;
    setOverview({ title: query.data.title, slug: query.data.slug, shortDescription: query.data.shortDescription, description: query.data.description, difficulty: query.data.difficulty, estimatedDurationMinutes: query.data.durationMinutes, certificateMode: query.data.certificateMode, certificatePriceMinor: query.data.certificatePriceMinor, certificateCurrency: query.data.certificateCurrency });
  }, [query.data]);
  const update = useMutation({ mutationFn: () => staffCoursesApi.update(id, { ...overview, learningOutcomes: query.data?.learningOutcomes ?? [], prerequisites: query.data?.prerequisites ?? [],  }), onSuccess: refresh });
  const addModule = useMutation({ mutationFn: () => staffCoursesApi.addModule(id, { title: moduleTitle, sortOrder: query.data?.modules.length ?? 0, isRequired: true }), onSuccess: async () => { setModuleTitle(""); await refresh(); } });
  const addLesson = useMutation({ mutationFn: ({ moduleId }: { moduleId: string }) => staffCoursesApi.addLesson(moduleId, { slug: "", title: lessonTitle, summary: "", type: "READING", durationMinutes: 10, sortOrder: query.data?.modules.find((m) => m.id === moduleId)?.lessons.length ?? 0, isRequired: true, content: { schemaVersion: 1, blocks: lessonText.trim() ? [{ id: crypto.randomUUID(), type: "paragraph", text: lessonText.trim() }] : [] } }), onSuccess: async () => { setLessonTitle(""); setLessonText(""); await refresh(); } });
  const submit = useMutation({ mutationFn: () => staffCoursesApi.submit(id), onSuccess: refresh });
  const newVersion = useMutation({ mutationFn: () => staffCoursesApi.createVersion(id), onSuccess: async () => { await refresh(); router.refresh(); } });
  const publish = useMutation({ mutationFn: () => staffCoursesApi.publish(id), onSuccess: refresh });
  const updateLesson = useMutation({ mutationFn: ({ lessonId, payload }: { lessonId: string; payload: Omit<CourseLesson, "id"> }) => staffCoursesApi.updateLesson(lessonId, payload), onSuccess: refresh });
  const addLink = useMutation({ mutationFn: ({ versionId, title, url }: { versionId: string; title: string; url: string }) => staffCoursesApi.addLessonLink(versionId,{title,url}), onSuccess: refresh });

  if (query.isLoading) return <p className="text-sm text-text-secondary">Loading course…</p>;
  if (query.isError || !query.data) return <div className="rounded-card border border-border bg-card p-6">Could not load this course. <Link href="/staff/courses" className="text-primary">Return to courses</Link></div>;
  const course = query.data;
  const editable = course.status === "DRAFT" || course.status === "CHANGES_REQUESTED";
  return <section>
    <div className="flex flex-wrap items-start justify-between gap-4">
      <div><Link href="/staff/courses" className="text-sm text-primary">← All courses</Link><p className="mt-3 text-xs font-semibold uppercase tracking-wide text-primary">Version {course.version} · {course.status.replaceAll("_", " ")}</p><h1 className="mt-1 font-heading text-3xl font-bold text-text">{course.title}</h1><p className="mt-2 max-w-2xl text-sm text-text-secondary">{course.shortDescription || course.description}</p></div>
      <div className="flex flex-wrap gap-2">{course.status === "PUBLISHED" && <button className="btn-secondary" disabled={newVersion.isPending} onClick={() => newVersion.mutate()}>Create new version</button>}{course.status === "APPROVED" && (role === "admin" || role === "super_admin") && <button className="btn-primary" disabled={publish.isPending} onClick={() => publish.mutate()}>Publish approved course</button>}{editable && <button className="btn-primary" disabled={submit.isPending || course.modules.length === 0} onClick={() => submit.mutate()}>Submit for review</button>}</div>
    </div>
    {(submit.isError || newVersion.isError || publish.isError || updateLesson.isError) && <p role="alert" className="mt-4 text-sm text-destructive">The action could not be completed. Check the course status and your permissions.</p>}
    <div className="mt-8 grid gap-6 lg:grid-cols-[minmax(0,1fr)_340px]">
      <div className="space-y-4">
        <div className="rounded-card border border-border bg-card p-5">
          <div className="flex items-center justify-between"><h2 className="font-semibold text-text">Curriculum</h2><span className="text-xs text-text-secondary">{course.modules.length} modules</span></div>
          {course.modules.length === 0 && <p className="mt-4 text-sm text-text-secondary">Add the first module to start building the course.</p>}
          {course.modules.map((module) => <div key={module.id} className="mt-4 rounded-lg border border-border p-4"><h3 className="font-medium text-text">{module.title}</h3><p className="mt-1 text-xs text-text-secondary">{module.lessons.length} lessons</p><div className="mt-3 space-y-3">{module.lessons.map((lesson) => <LessonEditor key={lesson.id} lesson={lesson} disabled={!editable || updateLesson.isPending || addLink.isPending} onSave={(payload) => updateLesson.mutate({ lessonId: lesson.id, payload })} onAddResource={(title,url) => lesson.versionId && addLink.mutate({versionId:lesson.versionId,title,url})} onUploadFile={async (file,title) => {
              if (!lesson.versionId) return;
              await staffCoursesApi.uploadLessonAsset(id, lesson.versionId, file, title);
              await refresh();
            }} onDownloadAsset={(assetId) => staffCoursesApi.assetDownloadURL(assetId)} />)}</div>
            {editable && <form className="mt-4 grid gap-2 border-t border-border pt-4" onSubmit={(e: FormEvent) => { e.preventDefault(); addLesson.mutate({ moduleId: module.id }); }}><p className="text-xs font-semibold text-text-secondary">Add a reading lesson</p><input required value={lessonTitle} onChange={(e) => setLessonTitle(e.target.value)} className="studio-input" placeholder="Lesson title"/><textarea value={lessonText} onChange={(e) => setLessonText(e.target.value)} className="studio-input min-h-20" placeholder="Opening paragraph (optional)"/><button disabled={addLesson.isPending} className="btn-secondary justify-self-start">Add reading lesson</button></form>}
          </div>)}
        </div>
        {editable && <form onSubmit={(e: FormEvent) => { e.preventDefault(); addModule.mutate(); }} className="flex flex-wrap gap-2 rounded-card border border-border bg-card p-5"><input required value={moduleTitle} onChange={(e) => setModuleTitle(e.target.value)} className="studio-input min-w-0 flex-1" placeholder="New module title"/><button disabled={addModule.isPending} className="btn-primary">Add module</button></form>}
      </div>
      <aside className="space-y-4">
        {(role === "admin" || role === "super_admin") && <StaffAssignmentPanel courseId={id} />}
        {editable && <form onSubmit={(e: FormEvent) => { e.preventDefault(); update.mutate(); }} className="space-y-3 rounded-card border border-border bg-card p-5"><h2 className="font-semibold text-text">Course overview</h2><Field label="Title"><input required value={overview.title} onChange={(e) => setOverview({ ...overview, title: e.target.value })} className="studio-input"/></Field><Field label="Slug"><input readOnly value={overview.slug} className="studio-input bg-background-secondary"/><span className="text-[11px] text-text-secondary">The course URL is stable after creation.</span></Field><Field label="Short description"><textarea value={overview.shortDescription} onChange={(e) => setOverview({ ...overview, shortDescription: e.target.value })} className="studio-input min-h-20"/></Field><Field label="Description"><textarea required minLength={20} value={overview.description} onChange={(e) => setOverview({ ...overview, description: e.target.value })} className="studio-input min-h-28"/></Field><Field label="Difficulty"><select value={overview.difficulty} onChange={(e) => setOverview({ ...overview, difficulty: e.target.value })} className="studio-input"><option value="BEGINNER">Beginner</option><option value="INTERMEDIATE">Intermediate</option><option value="ADVANCED">Advanced</option><option value="ALL_LEVELS">All levels</option></select></Field><Field label="Duration (minutes)"><input type="number" min={0} value={overview.estimatedDurationMinutes} onChange={(e) => setOverview({ ...overview, estimatedDurationMinutes: Number(e.target.value) })} className="studio-input"/></Field><Field label="Certificate"><select value={overview.certificateMode} onChange={(e) => setOverview({ ...overview, certificateMode: e.target.value as StaffCourseDetail["certificateMode"], certificatePriceMinor: e.target.value === "PAID" ? Math.max(1, overview.certificatePriceMinor) : 0 })} className="studio-input"><option value="DISABLED">Disabled</option><option value="FREE">Free</option><option value="PAID">Paid</option></select></Field>{overview.certificateMode === "PAID" && <Field label="Price (minor units)"><input required type="number" min={1} value={overview.certificatePriceMinor} onChange={(e) => setOverview({ ...overview, certificatePriceMinor: Number(e.target.value) })} className="studio-input"/></Field>}<button disabled={update.isPending} className="btn-primary w-full">{update.isPending ? "Saving…" : "Save overview"}</button>{update.isError&&<p className="text-xs text-destructive">Could not save course overview.</p>}</form>}
        {course.reviewHistory && course.reviewHistory.length > 0 && <div className="rounded-card border border-border bg-card p-5"><h2 className="font-semibold text-text">Review history</h2><ol className="mt-3 space-y-3">{course.reviewHistory.map((event,index)=><li key={`${event.action}-${event.createdAt}-${index}`} className="border-l-2 border-border pl-3"><p className="text-xs font-semibold text-text">{event.action.replaceAll("_"," ")}</p>{event.message && <p className="mt-1 text-xs text-text-secondary">{event.message}</p>}<time className="mt-1 block text-[11px] text-text-muted">{new Date(event.createdAt).toLocaleString()}</time></li>)}</ol></div>}
        <div className="rounded-card border border-border bg-card p-5"><h2 className="font-semibold text-text">Publishing rules</h2><ul className="mt-3 list-disc space-y-2 pl-5 text-xs leading-relaxed text-text-secondary"><li>Courses remain free to enrol in and learn.</li><li>Published versions are immutable.</li><li>Edits to a published course begin in a separate draft version.</li><li>Reviewer approval is required before publishing.</li></ul></div>
      </aside>
    </div>
  </section>;
}

function Field({ label, children }: { label: string; children: React.ReactNode }) { return <label className="block space-y-1.5"><span className="text-xs font-medium text-text-secondary">{label}</span>{children}</label>; }

function LessonEditor({ lesson, disabled, onSave, onAddResource, onUploadFile, onDownloadAsset }: { lesson: CourseLesson; disabled: boolean; onSave: (payload: Omit<CourseLesson, "id">) => void; onAddResource: (title:string,url:string) => void; onUploadFile: (file:File,title:string) => Promise<unknown> | void; onDownloadAsset: (assetId:string) => Promise<string> }) {
  const [editing,setEditing]=useState(false);
  const [resourceTitle,setResourceTitle]=useState("");
  const [resourceURL,setResourceURL]=useState("");
  const [file,setFile]=useState<File|null>(null);
  const [uploading,setUploading]=useState(false);
  const [uploadError,setUploadError]=useState("");
  const [downloadError,setDownloadError]=useState("");
  const [title,setTitle]=useState(lesson.title);
  const [text,setText]=useState(((lesson.content?.blocks ?? []).filter((b)=>b.type==="paragraph").map((b)=>String(b.text??"")).join("\n\n")));
  useEffect(()=>{setTitle(lesson.title);setText((lesson.content?.blocks??[]).filter((b)=>b.type==="paragraph").map((b)=>String(b.text??"")).join("\n\n"));},[lesson]);
  return <div className="rounded-md bg-background-secondary p-3"><div className="flex flex-wrap items-center justify-between gap-2"><div><p className="text-sm font-medium text-text">{lesson.title}</p><p className="mt-0.5 text-xs text-text-secondary">{lesson.type} · {lesson.durationMinutes} min</p>{lesson.resources?.map((resource)=>(resource.url ? <a key={resource.id} href={resource.url} target="_blank" rel="noreferrer" className="mt-1 block text-xs text-primary underline">{resource.title}</a> : <button key={resource.id} type="button" disabled={!resource.assetId} onClick={async()=>{try{const url=await onDownloadAsset(resource.assetId!);window.location.assign(url);setDownloadError("");}catch{setDownloadError("Could not create a secure download link.");}}} className="mt-1 block text-left text-xs text-primary underline disabled:text-text-muted">{resource.title} · download</button>))}</div>{!disabled&&<button type="button" onClick={()=>setEditing(!editing)} className="text-xs font-semibold text-primary">{editing?"Close":"Edit lesson"}</button>}</div>{editing&&<form className="mt-3 space-y-2" onSubmit={(e)=>{e.preventDefault();onSave({...lesson,title,content:{schemaVersion:1,blocks:text.trim()?[{id:crypto.randomUUID(),type:"paragraph",text:text.trim()}]:[]}});setEditing(false);}}><input required value={title} onChange={(e)=>setTitle(e.target.value)} className="studio-input"/><textarea value={text} onChange={(e)=>setText(e.target.value)} className="studio-input min-h-24" placeholder="Lesson reading content"/><button className="btn-secondary">Save lesson version</button></form>}{!disabled && lesson.versionId && <><form className="mt-3 grid gap-2 border-t border-border pt-3 sm:grid-cols-[1fr_1fr_auto]" onSubmit={(e)=>{e.preventDefault();onAddResource(resourceTitle,resourceURL);setResourceTitle("");setResourceURL("");}}><input required value={resourceTitle} onChange={(e)=>setResourceTitle(e.target.value)} className="studio-input" placeholder="Resource title"/><input required type="url" value={resourceURL} onChange={(e)=>setResourceURL(e.target.value)} className="studio-input" placeholder="https://…"/><button className="btn-secondary">Add link</button></form><form className="mt-3 flex flex-wrap items-center gap-2" onSubmit={async(e)=>{e.preventDefault();if(!file)return;const formElement=e.currentTarget;setUploading(true);setUploadError("");try{await onUploadFile(file,file.name);setFile(null);formElement.reset();}catch{setUploadError("Upload failed. Check file type, size, storage availability and scanner status.");}finally{setUploading(false);}}}><input aria-label="Upload lesson resource" type="file" accept="application/pdf,image/jpeg,image/png,image/webp" onChange={(e)=>setFile(e.target.files?.[0]??null)} className="min-w-0 flex-1 text-xs"/><button disabled={!file||uploading} className="btn-secondary">{uploading?"Uploading…":"Upload file"}</button></form>{uploadError&&<p role="alert" className="mt-2 text-xs text-destructive">{uploadError}</p>}{downloadError&&<p role="alert" className="mt-2 text-xs text-destructive">{downloadError}</p>}</>}</div>;
}
