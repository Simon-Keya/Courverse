import { describe, expect, it } from "vitest";
import { mapPublisher } from "./publisher.mapper";

describe("mapPublisher", () => {
  it("normalizes identifiers and missing optional profile fields", () => {
    const publisher = mapPublisher({ id: 42, name: "Courverse Educator" });

    expect(publisher.id).toBe("42");
    expect(publisher.slug).toBe("42");
    expect(publisher.name).toBe("Courverse Educator");
    expect(publisher.status).toBe("ACTIVE");
    expect(publisher.tier).toBe("STANDARD");
    expect(publisher.socials).toEqual({});
  });

  it("merges partial statistics and maps unknown enum values conservatively", () => {
    const publisher = mapPublisher({
      id: "publisher-1",
      status: "UNRECOGNIZED",
      tier: "UNRECOGNIZED",
      statistics: { totalStudents: 12 },
    });

    expect(publisher.status).toBe("PENDING");
    expect(publisher.tier).toBe("STANDARD");
    expect(publisher.statistics).toMatchObject({
      totalStudents: 12,
      totalCourses: 0,
      totalRevenue: 0,
    });
  });
});
