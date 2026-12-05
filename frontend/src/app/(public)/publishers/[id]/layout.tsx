import type { Metadata } from "next";

export const metadata: Metadata = {
  title: "Courses",
  description: "Explore courses and learning opportunities on Courverse.",
};

export default function LegacyPublisherLayout({ children }: { children: React.ReactNode }) {
  return children;
}
