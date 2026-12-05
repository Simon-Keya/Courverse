import Image from "next/image";
import { Target, Heart, Users, Rocket } from "lucide-react";

const values = [
  { icon: Target, title: "Visible progress", body: "Track lesson completion and assessment progress as you work through a course." },
  { icon: Heart, title: "Accessible learning", body: "Enrol in available courses without a course-enrolment fee." },
  { icon: Users, title: "Course creation", body: "Staff workspaces support course drafting, resource management, assignment and review." },
  { icon: Rocket, title: "Recognised achievement", body: "Eligible learners can obtain optional certificates where a course offers them." },
];

const platformPillars = [
  { title: "Explore", body: "Discover courses across technology, business, design, languages, and professional development." },
  { title: "Learn", body: "Enrol in available courses for free and work through lessons and assessments at your own pace." },
  { title: "Track progress", body: "Keep track of learning activity, course completion, and assessment progress." },
  { title: "Recognise achievement", body: "Where a course offers a certificate, eligible learners can choose an optional certificate after completion." },
];

export default function AboutPage() {
  return (
    <>
      <section className="border-b border-border bg-background-secondary py-20">
        <div className="container-page max-w-3xl text-center">
          <h1 className="font-heading text-4xl font-bold text-text sm:text-5xl">
            A learning platform built around progress.
          </h1>
          <p className="mt-5 text-lg text-text-secondary">
            Courverse brings course discovery, learning activities, progress tracking, and optional certificates together in one learning experience.
          </p>
        </div>
      </section>

      <section className="container-page py-20">
        <div className="grid gap-10 lg:grid-cols-2 lg:items-center">
          <div className="relative aspect-[4/3] overflow-hidden rounded-card border border-border">
            <Image
              src="https://images.unsplash.com/photo-1522202176988-66273c2fd55f?w=800&h=600&fit=crop"
              alt="People collaborating around a table"
              fill
              className="object-cover"
            />
          </div>
          <div>
            <h2 className="font-heading text-2xl font-bold text-text sm:text-3xl">Learning in one place</h2>
            <p className="mt-4 text-text-secondary">
              Learners can explore the catalogue, enrol in available courses without a course-enrolment fee, and follow lessons and assessments through their learning workspace.
            </p>
            <p className="mt-4 text-text-secondary">
              Certificates are separate from course access. When a course offers a certificate, eligible learners can review its terms and any applicable price before choosing whether to obtain it.
            </p>
          </div>
        </div>
      </section>

      <section className="border-y border-border bg-background-secondary py-16">
        <div className="container-page">
          <h2 className="text-center font-heading text-2xl font-bold text-text sm:text-3xl">How Courverse supports learning</h2>
          <div className="mt-10 grid gap-6 sm:grid-cols-2 lg:grid-cols-4">
            {platformPillars.map((pillar) => (
              <div key={pillar.title} className="rounded-card border border-border bg-card p-6">
                <h3 className="font-heading font-semibold text-text">{pillar.title}</h3>
                <p className="mt-2 text-sm text-text-secondary">{pillar.body}</p>
              </div>
            ))}
          </div>
        </div>
      </section>

      <section className="container-page py-20">
        <h2 className="text-center font-heading text-2xl font-bold text-text sm:text-3xl">What we believe</h2>
        <div className="mt-10 grid gap-6 sm:grid-cols-2 lg:grid-cols-4">
          {values.map((v) => (
            <div key={v.title} className="card-surface p-6">
              <span className="flex h-11 w-11 items-center justify-center rounded-full bg-primary-light text-primary">
                <v.icon className="h-5 w-5" />
              </span>
              <h3 className="mt-4 font-heading font-semibold text-text">{v.title}</h3>
              <p className="mt-2 text-sm text-text-secondary">{v.body}</p>
            </div>
          ))}
        </div>
      </section>
    </>
  );
}
