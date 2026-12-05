import type { Publisher } from "../types";

type PublisherApiPayload = {
  id: string | number;
  slug?: string | null;
  name?: string | null;
  email?: string | null;
  phone?: string | null;
  logo?: string | null;
  avatarUrl?: string | null;
  banner?: string | null;
  tagline?: string | null;
  description?: string | null;
  bio?: string | null;
  verified?: boolean | null;
  featured?: boolean | null;
  status?: string | null;
  tier?: string | null;
  socials?: Publisher["socials"];
  website?: string | null;
  coursesCount?: number | null;
  studentsCount?: number | null;
  ratingCount?: number | null;
  rating?: number | null;
  statistics?: Partial<Publisher["statistics"]> | null;
  createdAt?: string | null;
  updatedAt?: string | null;
};

function normalizeStatus(status: string | null | undefined): Publisher["status"] {
  switch (status) {
    case undefined:
    case null:
    case "ACTIVE":
      return "ACTIVE";
    case "PENDING":
    case "SUSPENDED":
    case "REJECTED":
      return status;
    default:
      return "PENDING";
  }
}

function normalizeTier(tier: string | null | undefined): Publisher["tier"] {
  switch (tier) {
    case "PRO":
    case "ENTERPRISE":
      return tier;
    default:
      return "STANDARD";
  }
}

/** Map a validated API boundary payload to the publisher domain model. */
export function mapPublisher(raw: PublisherApiPayload): Publisher {
  return {
    id: String(raw.id),
    slug: raw.slug ?? String(raw.id),
    name: raw.name ?? "",
    email: raw.email ?? "",
    phone: raw.phone ?? undefined,
    logo: raw.logo ?? raw.avatarUrl ?? undefined,
    banner: raw.banner ?? undefined,
    tagline: raw.tagline ?? undefined,
    description: raw.description ?? raw.bio ?? undefined,
    verified: Boolean(raw.verified),
    featured: Boolean(raw.featured),
    status: normalizeStatus(raw.status),
    tier: normalizeTier(raw.tier),
    socials: raw.socials ?? (raw.website ? { website: raw.website } : {}),
    statistics: {
      totalCourses: raw.statistics?.totalCourses ?? raw.coursesCount ?? 0,
      totalStudents: raw.statistics?.totalStudents ?? raw.studentsCount ?? 0,
      totalReviews: raw.statistics?.totalReviews ?? raw.ratingCount ?? 0,
      averageRating: raw.statistics?.averageRating ?? raw.rating ?? 0,
      totalCertificates: raw.statistics?.totalCertificates ?? 0,
      completionRate: raw.statistics?.completionRate ?? 0,
      totalRevenue: raw.statistics?.totalRevenue ?? 0,
      totalEnrollments: raw.statistics?.totalEnrollments ?? raw.studentsCount ?? 0,
    },
    createdAt: raw.createdAt ?? "",
    updatedAt: raw.updatedAt ?? "",
  };
}
