"use client";

import { use } from "react";
import { useQuery } from "@tanstack/react-query";
import { Award, Loader2 } from "lucide-react";
import { certificatesApi } from "@/api/modules/certificates";

export default function VerifyCertificatePage({
  params,
}: {
  params: Promise<{ credentialId: string }>;
}) {
  const { credentialId } = use(params);
  const q = useQuery({
    queryKey: ["certificate-verify", credentialId],
    queryFn: () => certificatesApi.verify(credentialId),
    retry: false,
  });

  return (
    <div className="container-page max-w-lg py-16 text-center">
      <Award className="mx-auto h-10 w-10 text-primary" />
      <h1 className="font-heading mt-4 text-2xl font-bold text-text">
        Certificate verification
      </h1>
      {q.isLoading && (
        <p className="mt-6 flex items-center justify-center gap-2 text-text-secondary">
          <Loader2 className="h-4 w-4 animate-spin" /> Checking…
        </p>
      )}
      {q.isError && (
        <p className="mt-6 text-text-secondary">
          This credential was not found or is no longer valid.
        </p>
      )}
      {q.data && (
        <div className="mt-8 rounded-card border border-border bg-card p-6 text-left">
          <p className="text-xs uppercase tracking-wide text-text-secondary">Status</p>
          <p className="font-semibold text-text">
            {q.data.valid ? "Valid" : q.data.status}
          </p>
          <p className="mt-4 text-xs uppercase tracking-wide text-text-secondary">Learner</p>
          <p className="text-text">{q.data.learnerName || "—"}</p>
          <p className="mt-4 text-xs uppercase tracking-wide text-text-secondary">Course</p>
          <p className="text-text">{q.data.courseTitle}</p>
          <p className="mt-4 text-xs uppercase tracking-wide text-text-secondary">Credential</p>
          <p className="font-mono text-sm text-text">{q.data.credentialId}</p>
          <p className="mt-4 text-xs uppercase tracking-wide text-text-secondary">Issued</p>
          <p className="text-text">{new Date(q.data.issuedAt).toLocaleString()}</p>
          {q.data.valid && (
            <a
              className="btn-primary mt-6 inline-flex"
              href={`${process.env.NEXT_PUBLIC_API_URL || ""}/certificates/${encodeURIComponent(q.data.credentialId)}/pdf`}
            >
              Download PDF
            </a>
          )}
        </div>
      )}
    </div>
  );
}
