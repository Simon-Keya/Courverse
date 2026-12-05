"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { useQuery, useQueries, useMutation, useQueryClient } from "@tanstack/react-query";
import { Award, ExternalLink, Loader2 } from "lucide-react";
import { certificatesApi } from "@/api/modules/certificates";
import { useMyLearning } from "@/hooks/use-learning";

export default function CertificatesPage() {
  const qc = useQueryClient();
  const paymentMethodsQ = useQuery({ queryKey: ["payments", "methods"], queryFn: () => certificatesApi.paymentMethods() });
  const mineQ = useQuery({
    queryKey: ["certificates", "mine"],
    queryFn: () => certificatesApi.mine(),
  });
  const learningQ = useMyLearning();
  const completed = (learningQ.data ?? []).filter((e) => e.status === "COMPLETED" || e.progressPercent >= 100);
  const coursePaymentQueries = useQueries({ queries: completed.map((course) => ({
    queryKey: ["payments", "methods", course.courseId],
    queryFn: () => certificatesApi.paymentMethods(course.courseId),
    enabled: Boolean(course.courseId),
  })) });
  const [busyCourse, setBusyCourse] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [paymentProviderByCourse, setPaymentProviderByCourse] = useState<Record<string, "stripe" | "paystack">>({});
  const [countryCode, setCountryCode] = useState("");
  const [pendingPaystackReference, setPendingPaystackReference] = useState<string | null>(null);
  const paystackStatusQ = useQuery({
    queryKey: ["certificates", "paystack-status", pendingPaystackReference],
    queryFn: () => certificatesApi.paystackStatus(pendingPaystackReference as string),
    enabled: Boolean(pendingPaystackReference),
    refetchInterval: (query) => {
      const status = query.state.data?.paymentStatus;
      return status === "SUCCEEDED" || status === "FAILED" || status === "CANCELLED" || status === "EXPIRED" ? false : 10000;
    },
  });

  useEffect(() => {
    if (paystackStatusQ.data?.paymentStatus === "SUCCEEDED") {
      qc.invalidateQueries({ queryKey: ["certificates", "mine"] });
    }
  }, [paystackStatusQ.data?.paymentStatus, qc]);

  const issueMut = useMutation({
    mutationFn: ({ courseId, provider }: { courseId: string; provider?: "stripe" | "paystack" }) => certificatesApi.issueOrCheckout(courseId, provider),
    onSuccess: (data) => {
      if (data.paymentRequired && data.checkoutUrl) {
        window.location.href = data.checkoutUrl;
        return;
      }
      qc.invalidateQueries({ queryKey: ["certificates", "mine"] });
    },
  });

  async function requestCert(courseId: string) {
    setError(null);
    setPendingPaystackReference(null);
    setBusyCourse(courseId);
    try {
      const courseIndex = completed.findIndex((course) => course.courseId === courseId);
      const methods = coursePaymentQueries[courseIndex]?.data?.methods ?? [];
      const preferredProvider = paymentProviderByCourse[courseId];
      const provider = preferredProvider && methods.some((method) => method.provider === preferredProvider)
        ? preferredProvider
        : methods.find((method) => method.primary)?.provider ?? methods[0]?.provider;
      await issueMut.mutateAsync({ courseId, provider });
    } catch {
      setError("Could not issue certificate or start payment. Ensure the course is completed.");
    } finally {
      setBusyCourse(null);
    }
  }

  useEffect(() => {
    const params = new URLSearchParams(window.location.search);
    const reference = params.get("reference");
    if (reference) setPendingPaystackReference(reference);
  }, []);

  useEffect(() => {
    if (paymentMethodsQ.data?.countryCode) setCountryCode(paymentMethodsQ.data.countryCode);
  }, [paymentMethodsQ.data?.countryCode]);

  return (
    <div className="container-page py-8">
      <h1 className="font-heading text-2xl font-bold text-text">Certificates</h1>
      <p className="mt-1 text-text-secondary">
        Certificates are optional. You can complete courses and learn for free without buying one.
        Stripe is the primary payment option. M-Pesa is available as an additional local option where enabled.
      </p>

      {error && <p className="mt-4 text-sm text-destructive">{error}</p>}
      {paystackStatusQ.data && (
        <p role="status" className="mt-4 rounded-card border border-border bg-card p-3 text-sm text-text">
          {paystackStatusQ.data.paymentStatus === "SUCCEEDED" ? "Payment confirmed. Your certificate has been issued." :
            ["FAILED", "CANCELLED", "EXPIRED"].includes(paystackStatusQ.data.paymentStatus) ? "Payment was not completed. Your course progress is unaffected; you can try again." : "We are confirming your payment. This page will update automatically."}
        </p>
      )}

      <section className="mt-8">
        <h2 className="text-sm font-semibold uppercase tracking-wide text-text-secondary">
          Your certificates
        </h2>
        {mineQ.isLoading && (
          <p className="mt-3 flex items-center gap-2 text-sm text-text-secondary">
            <Loader2 className="h-4 w-4 animate-spin" /> Loading…
          </p>
        )}
        {!mineQ.isLoading && (mineQ.data?.length ?? 0) === 0 && (
          <p className="mt-3 text-sm text-text-secondary">No certificates issued yet.</p>
        )}
        <ul className="mt-4 space-y-3">
          {(mineQ.data ?? []).map((c) => (
            <li
              key={c.id}
              className="flex flex-wrap items-center justify-between gap-3 rounded-card border border-border bg-card p-4"
            >
              <div>
                <p className="font-medium text-text">{c.courseTitle}</p>
                <p className="text-xs text-text-secondary">
                  {c.credentialId} · Issued {new Date(c.issuedAt).toLocaleDateString()}
                </p>
              </div>
              <Link
                href={`/verify/${encodeURIComponent(c.credentialId)}`}
                className="inline-flex items-center gap-1 text-sm text-primary"
              >
                Verify <ExternalLink className="h-3.5 w-3.5" />
              </Link>
            </li>
          ))}
        </ul>
      </section>

      <section className="mt-10">
        <div className="mb-4 max-w-sm space-y-3">
          <div>
            <label htmlFor="certificate-country" className="mb-1 block text-sm font-medium text-text">Billing country</label>
            <select id="certificate-country" value={countryCode} onChange={async (event) => {
              const value = event.target.value;
              setCountryCode(value);
              if (!value) return;
              try { await certificatesApi.updatePaymentCountry(value); await qc.invalidateQueries({ queryKey: ["payments", "methods"] }); }
              catch { setError("Could not save your billing country. Please try again."); }
            }} className="w-full rounded-md border border-border bg-card px-3 py-2 text-sm text-text">
              <option value="">Select your country</option>
              {[["DZ","Algeria"],["AO","Angola"],["BJ","Benin"],["BW","Botswana"],["BF","Burkina Faso"],["BI","Burundi"],["CV","Cabo Verde"],["CM","Cameroon"],["CF","Central African Republic"],["TD","Chad"],["KM","Comoros"],["CG","Congo"],["CD","DR Congo"],["CI","Côte d’Ivoire"],["DJ","Djibouti"],["EG","Egypt"],["GQ","Equatorial Guinea"],["ER","Eritrea"],["SZ","Eswatini"],["ET","Ethiopia"],["GA","Gabon"],["GM","Gambia"],["GH","Ghana"],["GN","Guinea"],["GW","Guinea-Bissau"],["KE","Kenya"],["LS","Lesotho"],["LR","Liberia"],["LY","Libya"],["MG","Madagascar"],["MW","Malawi"],["ML","Mali"],["MR","Mauritania"],["MU","Mauritius"],["MA","Morocco"],["MZ","Mozambique"],["NA","Namibia"],["NE","Niger"],["NG","Nigeria"],["RW","Rwanda"],["ST","São Tomé and Príncipe"],["SN","Senegal"],["SC","Seychelles"],["SL","Sierra Leone"],["SO","Somalia"],["ZA","South Africa"],["SS","South Sudan"],["SD","Sudan"],["TZ","Tanzania"],["TG","Togo"],["TN","Tunisia"],["UG","Uganda"],["ZM","Zambia"],["ZW","Zimbabwe"],["US","United States"],["GB","United Kingdom"],["CA","Canada"],["AU","Australia"],["DE","Germany"],["FR","France"],["NL","Netherlands"],["IE","Ireland"],["AE","United Arab Emirates"]].map(([code,label]) => <option key={code} value={code}>{label}</option>)}
            </select>
            <p className="mt-1 text-xs text-text-secondary">Available payment options are determined separately for each certificate using your billing country, the certificate currency and configured provider capabilities. This never affects free learning.</p>
          </div>
        </div>
        <h2 className="text-sm font-semibold uppercase tracking-wide text-text-secondary">
          Eligible completed courses
        </h2>
        {(completed.length === 0) && (
          <p className="mt-3 text-sm text-text-secondary">
            Complete a course from My Learning to become eligible.
          </p>
        )}
        <ul className="mt-4 space-y-3">
          {completed.map((e, index) => {
            const paymentInfo = coursePaymentQueries[index]?.data;
            const methods = paymentInfo?.methods ?? [];
            const isPaidCertificate = paymentInfo?.certificateMode === "PAID";
            const isDisabledCertificate = paymentInfo?.certificateMode === "DISABLED";
            const preferredProvider = paymentProviderByCourse[e.courseId];
            const selectedProvider = preferredProvider && methods.some((method) => method.provider === preferredProvider)
              ? preferredProvider
              : methods.find((method) => method.primary)?.provider ?? methods[0]?.provider ?? "";
            return (
              <li key={e.enrollmentId} className="flex flex-wrap items-center justify-between gap-3 rounded-card border border-border bg-card p-4">
                <div className="min-w-0 flex-1">
                  <div className="flex items-center gap-2">
                    <Award className="h-5 w-5 shrink-0 text-primary" />
                    <span className="font-medium text-text">{e.title}</span>
                  </div>
                  {paymentInfo?.certificateMode === "FREE" && <p className="mt-1 text-xs text-text-secondary">Free certificate — no payment required</p>}
                  {isDisabledCertificate && <p className="mt-1 text-xs text-text-secondary">Certificate issuance is disabled for this course.</p>}
                  {paymentInfo?.hasValidCertificate && <p className="mt-1 text-xs text-text-secondary">A valid certificate has already been issued for this course.</p>}
                  {paymentInfo && !paymentInfo.eligible && !isDisabledCertificate && <p className="mt-1 text-xs text-text-secondary">Complete all required lessons and assessments before requesting a certificate.</p>}
                  {isPaidCertificate && <p className="mt-1 text-xs text-text-secondary">Optional certificate purchase · {paymentInfo.currency}</p>}
                  {isPaidCertificate && methods.length > 0 && (
                    <div className="mt-2 max-w-xs">
                      <label htmlFor={`certificate-provider-${e.courseId}`} className="mb-1 block text-xs font-medium text-text-secondary">Payment method</label>
                      <select id={`certificate-provider-${e.courseId}`} value={selectedProvider} onChange={(event) => setPaymentProviderByCourse((current) => ({ ...current, [e.courseId]: event.target.value as "stripe" | "paystack" }))} className="w-full rounded-md border border-border bg-card px-3 py-2 text-sm text-text">
                        {methods.map((method) => <option key={method.provider} value={method.provider}>{method.label}{method.primary ? " — recommended" : ""}</option>)}
                      </select>
                    </div>
                  )}
                  {isPaidCertificate && methods.length === 0 && <p className="mt-1 text-xs text-text-secondary">No payment provider is enabled for this billing country and certificate currency.</p>}
                </div>
                <button type="button" className="btn-primary" disabled={busyCourse === e.courseId || isDisabledCertificate || paymentInfo?.eligible === false || paymentInfo?.hasValidCertificate === true || (isPaidCertificate && methods.length === 0)} onClick={() => requestCert(e.courseId)}>
                  {busyCourse === e.courseId ? <span className="inline-flex items-center gap-2"><Loader2 className="h-4 w-4 animate-spin" /> Working…</span> : "Get certificate"}
                </button>
              </li>
            );
          })}
        </ul>
      </section>
    </div>
  );
}
