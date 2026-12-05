"use client";

import { useState } from "react";
import { AlertCircle, Award, CheckCircle2, Loader2, Search } from "lucide-react";
import { certificatesApi } from "@/api/modules/certificates";

type Verification = {
  credentialId: string;
  status: string;
  courseTitle: string;
  learnerName: string;
  issuedAt: string;
  valid: boolean;
};

export default function AdminCertificatesPage() {
  const [credentialId, setCredentialId] = useState("");
  const [reason, setReason] = useState("");
  const [certificate, setCertificate] = useState<Verification | null>(null);
  const [replacementId, setReplacementId] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);

  async function lookup() {
    setBusy(true); setError(null); setNotice(null); setReplacementId(null); setCertificate(null);
    try { setCertificate(await certificatesApi.verify(credentialId.trim())); }
    catch { setError("Certificate could not be found. Check the credential ID and try again."); }
    finally { setBusy(false); }
  }

  async function act(action: "revoke" | "reissue") {
    if (!certificate) return;
    setBusy(true); setError(null); setNotice(null);
    try {
      if (action === "revoke") {
        const result = await certificatesApi.revoke(certificate.credentialId, reason);
        setCertificate({ ...certificate, status: result.status, valid: false });
        setNotice("Certificate revoked. The action has been recorded in the audit log.");
      } else {
        const result = await certificatesApi.reissue(certificate.credentialId, reason);
        setReplacementId(result.credentialId);
        setCertificate({ ...certificate, status: "REPLACED", valid: false });
        setNotice("Replacement certificate issued. No additional learner payment was taken.");
      }
      setReason("");
    } catch {
      setError("The certificate action could not be completed. Check its current status and your permissions.");
    } finally { setBusy(false); }
  }

  return (
    <div className="container-page py-8">
      <h1 className="font-heading text-2xl font-bold text-text">Certificate administration</h1>
      <p className="mt-1 max-w-2xl text-sm text-text-secondary">Look up a credential, revoke a valid certificate, or issue a replacement for a revoked certificate. Every administrative action requires a reason and is audit logged.</p>

      <section className="mt-8 max-w-2xl rounded-card border border-border bg-card p-5">
        <label htmlFor="credential-id" className="mb-2 block text-sm font-medium text-text">Credential ID</label>
        <div className="flex flex-col gap-2 sm:flex-row">
          <input id="credential-id" value={credentialId} onChange={(event) => setCredentialId(event.target.value)} placeholder="CV-…" className="min-w-0 flex-1 rounded-md border border-border bg-background px-3 py-2 text-sm text-text" />
          <button type="button" onClick={lookup} disabled={busy || !credentialId.trim()} className="btn-primary inline-flex items-center justify-center gap-2">
            {busy ? <Loader2 className="h-4 w-4 animate-spin" /> : <Search className="h-4 w-4" />} Find certificate
          </button>
        </div>
      </section>

      {error && <p role="alert" className="mt-4 flex items-center gap-2 text-sm text-destructive"><AlertCircle className="h-4 w-4" />{error}</p>}
      {notice && <p role="status" className="mt-4 flex items-center gap-2 text-sm text-text"><CheckCircle2 className="h-4 w-4" />{notice}</p>}

      {certificate && (
        <section className="mt-6 max-w-2xl rounded-card border border-border bg-card p-5">
          <div className="flex items-start gap-3">
            <Award className="mt-1 h-5 w-5 text-primary" />
            <div className="min-w-0 flex-1">
              <p className="font-semibold text-text">{certificate.courseTitle}</p>
              <p className="mt-1 text-sm text-text-secondary">{certificate.learnerName}</p>
              <p className="mt-1 break-all text-xs text-text-secondary">{certificate.credentialId}</p>
              <p className="mt-3 text-sm">Status: <span className="font-semibold">{certificate.status}</span></p>
              <p className="text-xs text-text-secondary">Issued {new Date(certificate.issuedAt).toLocaleString()}</p>
              {replacementId && <p className="mt-3 text-sm text-text">Replacement credential: <span className="font-semibold">{replacementId}</span></p>}
            </div>
          </div>

          {(certificate.status === "VALID" || certificate.status === "REVOKED") && (
            <div className="mt-6 border-t border-border pt-5">
              <label htmlFor="action-reason" className="mb-2 block text-sm font-medium text-text">Reason (10–500 characters)</label>
              <textarea id="action-reason" value={reason} onChange={(event) => setReason(event.target.value)} rows={3} maxLength={500} className="w-full rounded-md border border-border bg-background px-3 py-2 text-sm text-text" placeholder={certificate.status === "VALID" ? "Explain why this certificate must be revoked…" : "Explain why a replacement is required…"} />
              <div className="mt-3 flex flex-wrap gap-2">
                {certificate.status === "VALID" && <button type="button" disabled={busy || reason.trim().length < 10} onClick={() => act("revoke")} className="btn-primary">{busy ? "Processing…" : "Revoke certificate"}</button>}
                {certificate.status === "REVOKED" && <button type="button" disabled={busy || reason.trim().length < 10} onClick={() => act("reissue")} className="btn-primary">{busy ? "Processing…" : "Issue replacement"}</button>}
              </div>
            </div>
          )}
        </section>
      )}
    </div>
  );
}
