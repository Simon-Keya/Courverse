import { describe, expect, it } from "vitest";
import { normalizeCourse } from "./course";

describe("normalizeCourse", () => {
  it("derives a stable category slug when the API omits one", () => {
    const course = normalizeCourse({
      id: "course-1",
      title: "Foundations of Data",
      category: { id: "category-1", name: "Data & AI" },
      difficulty: null,
    });

    expect(course.category).toMatchObject({
      id: "category-1",
      name: "Data & AI",
      slug: "data-ai",
    });
    expect(course.level).toBeUndefined();
  });

  it("keeps a string category and nullable difficulty safe for the UI", () => {
    const course = normalizeCourse({
      id: "course-2",
      title: "Learning Basics",
      category: "Foundations",
      difficulty: null,
    });

    expect(course.category).toBe("Foundations");
    expect(course.level).toBeUndefined();
  });
});
