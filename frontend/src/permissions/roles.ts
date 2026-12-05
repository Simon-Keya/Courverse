import type { AppRole } from "@/api/modules/auth";

export type { AppRole } from "@/api/modules/auth";

export const ALL_ROLES: AppRole[] = [
  "learner",
  "course_author",
  "course_reviewer",
  "support",
  "admin",
  "super_admin",
];

/** Role-aware route map. Legacy publisher URLs are compatibility redirects into the staff workspace. */
export const ROUTE_ROLE_MAP: { prefix: string; roles: AppRole[] }[] = [
  { prefix: "/admin", roles: ["admin", "super_admin"] },
  { prefix: "/staff", roles: ["course_author", "course_reviewer", "admin", "super_admin"] },
  { prefix: "/publisher", roles: ["publisher", "course_author", "course_reviewer", "admin", "super_admin"] },
  { prefix: "/dashboard", roles: ALL_ROLES },
  { prefix: "/my-learning", roles: ["learner"] },
  { prefix: "/rewards", roles: ["learner"] },
  { prefix: "/certificates", roles: ["learner"] },
  { prefix: "/profile", roles: ALL_ROLES },
  { prefix: "/notifications", roles: ALL_ROLES },
  { prefix: "/wishlist", roles: ["learner"] },
];

export function roleHome(role: AppRole | string | undefined): string {
  switch (role) {
    case "admin":
    case "super_admin":
      return "/admin/dashboard";
    case "publisher":
      return "/courses";
    case "course_author":
    case "course_reviewer":
      return "/staff/courses";
    case "support":
      return "/dashboard";
    default:
      return "/dashboard";
  }
}

export function rolesForPath(pathname: string): AppRole[] | null {
  const hit = ROUTE_ROLE_MAP.find(
    (route) => pathname === route.prefix || pathname.startsWith(`${route.prefix}/`),
  );
  return hit ? hit.roles : null;
}

export function isRoleAllowed(
  pathname: string,
  role: string | undefined | null,
): boolean {
  const allowed = rolesForPath(pathname);
  return !allowed || (!!role && allowed.includes(role as AppRole));
}
