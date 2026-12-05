import Link from "next/link";
import { Check, GraduationCap, ShieldCheck } from "lucide-react";
import { Button } from "@/components/ui/button";

const learningIncludes = [
  "Browse available courses",
  "Enrol in free courses",
  "Track lesson and assessment progress",
  "Complete course assessments",
];

export default function PricingPage() {
  return (
    <>
      <section className="border-b border-border bg-background-secondary py-20 text-center">
        <div className="container-page">
          <span className="badge-pill bg-primary-light text-primary-hover mx-auto inline-flex items-center gap-2">
            <GraduationCap className="h-3.5 w-3.5" /> Straightforward learning access
          </span>
          <h1 className="mt-5 font-heading text-4xl font-bold text-text sm:text-5xl">
            Learn for free. Choose certificates when you need them.
          </h1>
          <p className="mx-auto mt-4 max-w-2xl text-lg text-text-secondary">
            Course learning and enrolment are free. Some courses may offer an optional paid certificate after you meet their completion requirements.
          </p>
        </div>
      </section>

      <section className="container-page grid gap-6 py-16 lg:grid-cols-2">
        <article className="card-surface p-8">
          <span className="inline-flex h-11 w-11 items-center justify-center rounded-full bg-primary-light text-primary">
            <GraduationCap className="h-5 w-5" />
          </span>
          <h2 className="mt-5 font-heading text-2xl font-bold text-text">Learning access</h2>
          <p className="mt-2 text-sm text-text-secondary">No subscription or course-enrolment payment is required for the current free-learning model.</p>
          <ul className="mt-6 space-y-3">
            {learningIncludes.map((item) => (
              <li key={item} className="flex items-start gap-2.5 text-sm text-text">
                <Check className="mt-0.5 h-4 w-4 shrink-0 text-primary" /> {item}
              </li>
            ))}
          </ul>
          <Link href="/courses" className="mt-8 block">
            <Button className="w-full">Browse courses</Button>
          </Link>
        </article>

        <article className="card-surface p-8">
          <span className="inline-flex h-11 w-11 items-center justify-center rounded-full bg-background-secondary text-text">
            <ShieldCheck className="h-5 w-5" />
          </span>
          <h2 className="mt-5 font-heading text-2xl font-bold text-text">Optional certificates</h2>
          <p className="mt-2 text-sm text-text-secondary">Certificate availability and pricing depend on the course. The certificate may be free or available for an optional fee after completion.</p>
          <ul className="mt-6 space-y-3 text-sm text-text">
            <li className="flex items-start gap-2.5"><Check className="mt-0.5 h-4 w-4 shrink-0 text-primary" /> Course completion is required before certificate checkout.</li>
            <li className="flex items-start gap-2.5"><Check className="mt-0.5 h-4 w-4 shrink-0 text-primary" /> Any applicable price and currency are shown before payment.</li>
            <li className="flex items-start gap-2.5"><Check className="mt-0.5 h-4 w-4 shrink-0 text-primary" /> Available payment methods depend on the learner&apos;s country and course currency.</li>
          </ul>
          <p className="mt-8 rounded-card border border-border bg-background-secondary p-4 text-xs text-text-secondary">Stripe is the primary international payment provider where enabled. Paystack supports eligible Kenya-based KES checkout. Payment is optional and does not unlock course learning.</p>
        </article>
      </section>
    </>
  );
}
