import Link from "next/link";
import { GraduationCap, BookOpen, Target, Award } from "lucide-react";

export default function AuthLayout({ children }: { children: React.ReactNode }) {
  return (
    <div className="grid min-h-screen lg:grid-cols-2">
      {/* Form side */}
      <div className="flex flex-col justify-between px-6 py-8 sm:px-12">
        <Link href="/" className="flex items-center gap-2">
          <span className="flex h-8 w-8 items-center justify-center rounded-lg bg-primary text-white">
            <GraduationCap className="h-5 w-5" />
          </span>
          <span className="font-heading text-lg font-bold text-text">Courverse</span>
        </Link>

        <div className="mx-auto w-full max-w-sm py-12">{children}</div>

        <p className="text-center text-xs text-text-secondary">
          © {new Date().getFullYear()} Courverse. All rights reserved.
        </p>
      </div>

      {/* Brand side */}
      <div className="relative hidden overflow-hidden bg-background-secondary lg:flex lg:flex-col lg:items-center lg:justify-center lg:border-l lg:border-border">
        <div className="absolute inset-0 bg-[radial-gradient(circle_at_top_left,_#DCFCE7,_transparent_55%)]" />
        <div className="relative w-full max-w-sm px-8">
          <div className="card-surface p-6">
            <p className="text-sm text-text-secondary">Your learning journey</p>
            <p className="mt-1 font-heading text-lg font-semibold text-text">Make progress at your pace</p>
            <p className="mt-2 text-sm text-text-secondary">
              Build practical skills with courses designed to support your goals.
            </p>
            <div className="mt-5 grid grid-cols-3 gap-3">
              <div className="rounded-card border border-border bg-background-secondary p-3 text-center">
                <BookOpen className="mx-auto h-5 w-5 text-primary" />
                <p className="mt-2 text-xs font-semibold text-text">Learn</p>
              </div>
              <div className="rounded-card border border-border bg-background-secondary p-3 text-center">
                <Target className="mx-auto h-5 w-5 text-primary" />
                <p className="mt-2 text-xs font-semibold text-text">Practice</p>
              </div>
              <div className="rounded-card border border-border bg-background-secondary p-3 text-center">
                <Award className="mx-auto h-5 w-5 text-primary" />
                <p className="mt-2 text-xs font-semibold text-text">Achieve</p>
              </div>
            </div>
          </div>

          <p className="mt-8 text-center font-heading text-xl font-semibold text-text">
            Learn skills that move you forward.
          </p>
          <p className="mt-2 text-center text-sm text-text-secondary">
            Sign in or create a free account to continue with Courverse.
          </p>
        </div>
      </div>
    </div>
  );
}
