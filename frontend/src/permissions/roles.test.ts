import { describe, it, expect } from "vitest";
import { isRoleAllowed, roleHome, rolesForPath } from "./roles";

describe("RBAC roles map", () => {
  it("maps admin routes to admin roles only", () => {
    const roles = rolesForPath("/admin/dashboard");
    expect(roles).toEqual(["admin", "super_admin"]);
    expect(isRoleAllowed("/admin/users", "learner")).toBe(false);
    expect(isRoleAllowed("/admin/users", "admin")).toBe(true);
  });

  it("keeps legacy publisher URLs as compatibility routes only", () => {
    expect(isRoleAllowed("/publisher/courses", "publisher")).toBe(true);
    expect(isRoleAllowed("/publisher/courses", "learner")).toBe(false);
    expect(roleHome("publisher")).toBe("/courses");
  });

  it("sends each role to the correct home", () => {
    expect(roleHome("admin")).toBe("/admin/dashboard");
    expect(roleHome("learner")).toBe("/dashboard");
  });
});

describe("route authorization boundaries", () => {
  it("does not treat similarly prefixed paths as protected route descendants", () => {
    expect(rolesForPath("/administrator")).toBeNull();
    expect(rolesForPath("/staffing")).toBeNull();
    expect(rolesForPath("/dashboard-old")).toBeNull();
  });

  it("matches nested protected paths while preserving public unknown routes", () => {
    expect(rolesForPath("/admin/users/123")).toEqual(["admin", "super_admin"]);
    expect(rolesForPath("/my-learning/course/intro/lesson/1")).toEqual(["learner"]);
    expect(rolesForPath("/courses")).toBeNull();
    expect(isRoleAllowed("/courses", undefined)).toBe(true);
  });

  it("restricts staff and learner workspaces to their intended roles", () => {
    expect(isRoleAllowed("/staff/courses", "course_author")).toBe(true);
    expect(isRoleAllowed("/staff/courses", "course_reviewer")).toBe(true);
    expect(isRoleAllowed("/staff/courses", "support")).toBe(false);
    expect(isRoleAllowed("/my-learning", "learner")).toBe(true);
    expect(isRoleAllowed("/my-learning", "admin")).toBe(false);
    expect(isRoleAllowed("/certificates/issued", "publisher")).toBe(false);
  });

  it("does not authorize protected routes for missing or unknown roles", () => {
    expect(isRoleAllowed("/admin", undefined)).toBe(false);
    expect(isRoleAllowed("/admin", null)).toBe(false);
    expect(isRoleAllowed("/admin", "root")).toBe(false);
    expect(isRoleAllowed("/profile", "root")).toBe(false);
  });

  it("maps every supported role to a stable landing route", () => {
    expect(roleHome("learner")).toBe("/dashboard");
    expect(roleHome("publisher")).toBe("/courses");
    expect(roleHome("course_author")).toBe("/staff/courses");
    expect(roleHome("course_reviewer")).toBe("/staff/courses");
    expect(roleHome("support")).toBe("/dashboard");
    expect(roleHome("super_admin")).toBe("/admin/dashboard");
    expect(roleHome("unrecognized")).toBe("/dashboard");
    expect(roleHome(undefined)).toBe("/dashboard");
  });
});
