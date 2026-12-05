"use client";

import Link from "next/link";
import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { staffCoursesApi } from "@/api/modules/staff-courses";

export default function StaffReviewPage() {
  const [messages, setMessages] = useState<Record<string,string>>({});
  const qc=useQueryClient();
  const query=useQuery({queryKey:["staff-review-queue"],queryFn:staffCoursesApi.reviewQueue});
  const refresh=()=>qc.invalidateQueries({queryKey:["staff-review-queue"]});
  const approve=useMutation({mutationFn:(id:string)=>staffCoursesApi.approve(id),onSuccess:refresh});
  const request=useMutation({mutationFn:({id,message}:{id:string;message:string})=>staffCoursesApi.requestChanges(id,message),onSuccess:refresh});
  return <section><p className="text-sm font-semibold uppercase tracking-wide text-primary">Quality assurance</p><h1 className="mt-1 font-heading text-3xl font-bold text-text">Course review queue</h1><p className="mt-2 text-sm text-text-secondary">Review submitted course drafts before they can be published.</p>
    {query.isLoading&&<p className="mt-8 text-sm text-text-secondary">Loading review queue…</p>}{query.isError&&<p role="alert" className="mt-8 text-sm text-destructive">Could not load the review queue.</p>}{!query.isLoading&&!query.isError&&(query.data?.length??0)===0&&<div className="mt-8 rounded-card border border-border bg-card p-8 text-sm text-text-secondary">No courses are waiting for review.</div>}
    <div className="mt-6 space-y-3">{query.data?.map((course)=><article key={course.id} className="rounded-card border border-border bg-card p-5"><div className="flex flex-wrap items-start justify-between gap-3"><div><h2 className="font-semibold text-text">{course.title}</h2><p className="mt-1 text-xs text-text-secondary">Version {course.version} · {course.slug}</p><Link href={`/staff/courses/${course.id}`} className="mt-2 inline-block text-xs font-semibold text-primary">Open course draft →</Link></div><span className="rounded-full bg-amber-50 px-3 py-1 text-xs font-medium text-amber-800">In review</span></div><label className="mt-4 block text-xs font-medium text-text-secondary">Feedback for author<textarea value={messages[course.id]??""} onChange={(e)=>setMessages({...messages,[course.id]:e.target.value})} className="studio-input mt-1 min-h-20" placeholder="Explain required corrections if requesting changes." /></label><div className="mt-3 flex flex-wrap justify-end gap-2"><button disabled={request.isPending||(messages[course.id]??"").trim().length<5} onClick={()=>request.mutate({id:course.id,message:messages[course.id]??""})} className="btn-secondary">Request changes</button><button disabled={approve.isPending} onClick={()=>approve.mutate(course.id)} className="btn-primary">Approve</button></div></article>)}</div>
  </section>;
}
