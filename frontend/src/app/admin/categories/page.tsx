"use client";

import { FormEvent, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import apiClient from "@/api/client";
import { categoriesApi, type Category } from "@/api/modules/categories";

export default function AdminCategoriesPage() {
  const [name,setName]=useState("");
  const [description,setDescription]=useState("");
  const qc=useQueryClient();
  const query=useQuery({queryKey:["categories"],queryFn:categoriesApi.list});
  const create=useMutation({mutationFn:async()=>{const slug=name.trim().toLowerCase().replace(/[^a-z0-9]+/g,"-").replace(/^-|-$/g,"");return apiClient.post("/staff/categories",{name,slug,description,sortOrder:0});},onSuccess:async()=>{setName("");setDescription("");await qc.invalidateQueries({queryKey:["categories"]});}});
  const deactivate=useMutation({mutationFn:(category:Category)=>apiClient.patch(`/staff/categories/${category.id}`,{name:category.name,slug:category.slug,description:category.description??"",sortOrder:category.sortOrder??category.orderIndex??0,isActive:false}),onSuccess:()=>qc.invalidateQueries({queryKey:["categories"]})});
  function submit(e:FormEvent){e.preventDefault();create.mutate();}
  return <div className="container-page py-8"><h1 className="font-heading text-2xl font-bold text-text">Admin · Categories</h1><p className="mt-1 text-sm text-text-secondary">Manage the public catalogue taxonomy.</p>
    <form onSubmit={submit} className="mt-6 grid gap-3 rounded-card border border-border bg-card p-5 sm:grid-cols-[1fr_1fr_auto] sm:items-end"><label className="block text-sm font-medium text-text">Name<input required minLength={2} value={name} onChange={(e)=>setName(e.target.value)} className="studio-input mt-1" placeholder="Category name"/></label><label className="block text-sm font-medium text-text">Description<input value={description} onChange={(e)=>setDescription(e.target.value)} className="studio-input mt-1" placeholder="Optional description"/></label><button disabled={create.isPending} className="btn-primary">{create.isPending?"Creating…":"Add category"}</button></form>
    {create.isError&&<p role="alert" className="mt-3 text-sm text-destructive">Could not create category. Check for a duplicate name or slug and confirm your admin permission.</p>}
    {query.isLoading&&<p className="mt-8 text-sm text-text-secondary">Loading categories…</p>}{query.isError&&<p role="alert" className="mt-8 text-sm text-destructive">Could not load categories. <button onClick={()=>query.refetch()} className="font-semibold text-primary">Retry</button></p>}
    <div className="mt-6 overflow-hidden rounded-card border border-border bg-card"><ul className="divide-y divide-border">{query.data?.map((category)=><li key={category.id} className="flex flex-wrap items-center justify-between gap-3 px-5 py-4"><div><p className="font-medium text-text">{category.name}</p><p className="mt-1 text-xs text-text-secondary">/{category.slug} · {category.courseCount??0} published courses</p></div><button disabled={deactivate.isPending} onClick={()=>deactivate.mutate(category)} className="text-xs font-semibold text-destructive">Deactivate</button></li>)}</ul>{!query.isLoading&&(query.data?.length??0)===0&&<p className="p-6 text-sm text-text-secondary">No categories have been created.</p>}</div>
  </div>;
}
