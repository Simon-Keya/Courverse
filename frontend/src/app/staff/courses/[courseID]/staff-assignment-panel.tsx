"use client";

import { useMemo, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { staffCoursesApi, type CourseStaffAssignment } from "@/api/modules/staff-courses";

type AssignmentRole = CourseStaffAssignment["role"];

export default function StaffAssignmentPanel({ courseId }: { courseId: string }) {
  const qc = useQueryClient();
  const [role, setRole] = useState<AssignmentRole>("AUTHOR");
  const [search, setSearch] = useState("");
  const [userId, setUserId] = useState("");
  const staffQuery = useQuery({ queryKey: ["course-staff", courseId], queryFn: () => staffCoursesApi.courseStaff(courseId) });
  const usersQuery = useQuery({ queryKey: ["assignable-staff", role, search], queryFn: () => staffCoursesApi.assignableUsers(role, search), staleTime: 15_000 });
  const availableUsers = useMemo(() => (usersQuery.data ?? []).filter((u) => !(staffQuery.data ?? []).some((s) => s.userId === u.id && s.role === role)), [usersQuery.data, staffQuery.data, role]);
  const refresh = async () => { await qc.invalidateQueries({ queryKey: ["course-staff", courseId] }); await qc.invalidateQueries({ queryKey: ["assignable-staff"] }); };
  const assign = useMutation({ mutationFn: () => staffCoursesApi.assignStaff(courseId, userId, role), onSuccess: async () => { setUserId(""); await refresh(); } });
  const remove = useMutation({ mutationFn: (item: CourseStaffAssignment) => staffCoursesApi.removeStaff(courseId, item.userId, item.role), onSuccess: refresh });

  return <section className="rounded-card border border-border bg-card p-5">
    <div className="flex items-start justify-between gap-3"><div><h2 className="font-semibold text-text">Course team</h2><p className="mt-1 text-xs text-text-secondary">Assign internal authors, reviewers and managers. Permissions are enforced by the API.</p></div><span className="rounded-full bg-background-secondary px-2 py-1 text-xs text-text-secondary">Admin</span></div>
    {staffQuery.isLoading ? <p className="mt-4 text-sm text-text-secondary">Loading assignments…</p> : staffQuery.isError ? <p role="alert" className="mt-4 text-sm text-destructive">Could not load course assignments.</p> : <ul className="mt-4 divide-y divide-border">{(staffQuery.data ?? []).length === 0 && <li className="py-3 text-sm text-text-secondary">No staff assigned yet.</li>}{(staffQuery.data ?? []).map((item) => <li key={`${item.userId}-${item.role}`} className="flex items-center justify-between gap-3 py-3"><div className="min-w-0"><p className="truncate text-sm font-medium text-text">{[item.firstName,item.lastName].filter(Boolean).join(" ") || item.email}</p><p className="truncate text-xs text-text-secondary">{item.email} · {item.role.toLowerCase()}</p></div><button type="button" onClick={() => remove.mutate(item)} disabled={remove.isPending} className="shrink-0 text-xs font-medium text-destructive disabled:opacity-50">Remove</button></li>)}</ul>}
    <form className="mt-4 space-y-3 border-t border-border pt-4" onSubmit={(event) => { event.preventDefault(); if (userId) assign.mutate(); }}>
      <h3 className="text-sm font-semibold text-text">Add a team member</h3>
      <label className="block space-y-1"><span className="text-xs text-text-secondary">Assignment</span><select className="studio-input" value={role} onChange={(event) => { setRole(event.target.value as AssignmentRole); setUserId(""); }}><option value="AUTHOR">Course author</option><option value="REVIEWER">Course reviewer</option><option value="MANAGER">Course manager (admin)</option></select></label>
      <label className="block space-y-1"><span className="text-xs text-text-secondary">Find staff</span><input className="studio-input" value={search} onChange={(event) => setSearch(event.target.value)} placeholder="Search name or email" /></label>
      <label className="block space-y-1"><span className="text-xs text-text-secondary">Eligible account</span><select className="studio-input" required value={userId} onChange={(event) => setUserId(event.target.value)}><option value="">Select an account</option>{availableUsers.map((user) => <option key={user.id} value={user.id}>{[user.firstName,user.lastName].filter(Boolean).join(" ") || user.email} — {user.email}</option>)}</select></label>
      {usersQuery.isError && <p role="alert" className="text-xs text-destructive">Could not search staff accounts.</p>}
      {(assign.isError || remove.isError) && <p role="alert" className="text-xs text-destructive">The assignment change could not be saved. Check the account role and permissions.</p>}
      <button type="submit" disabled={!userId || assign.isPending} className="btn-primary w-full">{assign.isPending ? "Assigning…" : "Assign to course"}</button>
    </form>
  </section>;
}
