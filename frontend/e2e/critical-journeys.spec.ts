import { expect, test } from "@playwright/test";

test.beforeEach(async ({ page }) => {
  await page.route("**/api/v1/courses**", (route) => route.fulfill({ json: { data: [], meta: { total: 0, totalPages: 1 } } }));
  await page.route("**/api/v1/categories", (route) => route.fulfill({ json: [] }));
  await page.route("**/auth/me", (route) => route.fulfill({
    status: 401,
    json: { error: { code: "UNAUTHENTICATED", message: "Authentication required" } },
  }));
});

test.describe("public discovery journey", () => {
  test("home page exposes the core course discovery paths", async ({ page }) => {
    await page.goto("/");
    await expect(page.getByRole("heading", { name: "Learn skills that move your career forward" })).toBeVisible();
    await expect(page.getByRole("link", { name: /browse courses/i }).first()).toHaveAttribute("href", "/courses");
    await expect(page.getByRole("link", { name: /explore categories/i })).toHaveAttribute("href", "/categories");
    await expect(page.getByRole("searchbox", { name: "Search courses" })).toBeVisible();
  });

  test("about page describes product capabilities without unverified scale claims", async ({ page }) => {
    await page.goto("/about");
    await expect(page.getByRole("heading", { name: "A learning platform built around progress." })).toBeVisible();
    await expect(page.getByRole("heading", { name: "How Courverse supports learning" })).toBeVisible();
    await expect(page.getByText(/240K\+|1,200\+|95K\+|80\+/)).toHaveCount(0);
    await expect(page.getByText(/We were engineers|our own online courses/)).toHaveCount(0);
  });

  test("course catalogue loads and gives a clear empty state", async ({ page }) => {
    await page.route("**/api/v1/courses**", (route) => route.fulfill({ json: { data: [], meta: { total: 0, totalPages: 1 } } }));
    await page.route("**/api/v1/categories", (route) => route.fulfill({ json: [] }));
    await page.goto("/courses");
    await expect(page.getByRole("heading", { name: "Browse courses" })).toBeVisible();
    await expect(page.getByText("No courses match your filters")).toBeVisible();
  });

  test("course search submits the entered query", async ({ page }) => {
    await page.goto("/");
    await page.getByRole("searchbox", { name: "Search courses" }).fill("product design");
    await page.getByRole("searchbox", { name: "Search courses" }).press("Enter");
    await expect(page).toHaveURL(/\/search\?q=product(?:%20|\+)design/);
  });
});

test.describe("account access journey", () => {
  test("login rejects an invalid email and missing password before submission", async ({ page }) => {
    await page.goto("/login");
    await expect(page.getByRole("heading", { name: "Welcome back" })).toBeVisible();
    await page.getByLabel("Email").fill("not-an-email");
    await page.getByRole("button", { name: "Sign in" }).click();
    await expect(page.getByText("Enter a valid email")).toBeVisible();
    await expect(page.getByText("Enter your password")).toBeVisible();
  });

  test("unauthenticated learner and admin routes return the visitor to login", async ({ page }) => {
    await page.goto("/dashboard");
    await expect(page).toHaveURL(/\/login\?callbackUrl=/);
    await page.goto("/admin/dashboard");
    await expect(page).toHaveURL(/\/login\?callbackUrl=/);
    await page.goto("/staff/courses");
    await expect(page).toHaveURL(/\/login\?callbackUrl=/);
  });

  test("a learner session cannot enter the administrator workspace", async ({ page }) => {
    await page.route("**/auth/me", (route) => route.fulfill({
      status: 200,
      json: { id: "e2e-learner", username: "learner-test", email: "learner@example.test", role: "learner" },
    }));
    await page.goto("/admin/dashboard");
    await expect(page).toHaveURL(/\/dashboard$/);
    await expect(page.getByRole("heading", { name: "Welcome back, learner-test" })).toBeVisible();
  });

  test("a learner can enrol in a free course without initiating a payment", async ({ page }) => {
    const enrollmentRequests: string[] = [];
    const paymentRequests: string[] = [];

    await page.route("**/auth/me", (route) => route.fulfill({
      status: 200,
      json: { id: "e2e-learner", username: "learner-test", email: "learner@example.test", role: "learner" },
    }));
    await page.route("**/api/v1/my-learning", (route) => route.fulfill({ json: { enrollments: [] } }));
    await page.route("**/api/v1/courses/course-free-e2e", (route) => route.fulfill({
      json: {
        id: "course-free-e2e",
        title: "Foundations of Product Design",
        shortDescription: "A free introductory course.",
        description: "Learn the foundations at your own pace.",
        certificateMode: "PAID",
        certificatePriceMinor: 1500,
        certificateCurrency: "USD",
      },
    }));
    await page.route("**/api/v1/courses/course-free-e2e/enroll", (route) => {
      enrollmentRequests.push(route.request().method());
      return route.fulfill({ status: 201, json: { courseId: "course-free-e2e", status: "ACTIVE" } });
    });
    await page.route("**/api/v1/courses/course-free-e2e/learn", (route) => route.fulfill({
      json: {
        courseId: "course-free-e2e",
        courseVersionId: "version-e2e",
        title: "Foundations of Product Design",
        slug: "foundations-of-product-design",
        status: "PUBLISHED",
        enrollmentId: "enrollment-e2e",
        progressPercent: 0,
        completed: false,
        modules: [{
          id: "module-e2e", title: "Getting started", sortOrder: 1, isRequired: true,
          lessons: [{ id: "lesson-e2e", slug: "welcome", title: "Welcome", type: "TEXT", sortOrder: 1, isRequired: true, estimatedMinutes: 5, progressStatus: "NOT_STARTED" }],
        }],
      },
    }));
    await page.route("**/api/v1/courses/course-free-e2e/assessments", (route) => route.fulfill({ json: { assessments: [] } }));
    await page.route("**/api/v1/courses/course-free-e2e/lessons/lesson-e2e", (route) => route.fulfill({
      json: { id: "lesson-e2e", moduleId: "module-e2e", versionId: "version-e2e", title: "Welcome", summary: "Start here.", type: "TEXT", content: "Your learning starts here.", estimatedMinutes: 5, isRequired: true, progressStatus: "NOT_STARTED", resources: [] },
    }));
    await page.route("**/api/v1/**/payments/**", (route) => {
      paymentRequests.push(route.request().url());
      return route.fulfill({ status: 500, json: { message: "Payment must not be requested for enrolment" } });
    });

    await page.goto("/courses/course-free-e2e");
    await expect(page.getByText("Enrol and study at no cost.")).toBeVisible();
    await page.getByRole("button", { name: "Enrol free" }).click();
    await expect(page).toHaveURL(/\/courses\/course-free-e2e\/learn$/);
    await expect(page.getByRole("heading", { name: "Welcome" })).toBeVisible();
    expect(enrollmentRequests).toEqual(["POST"]);
    expect(paymentRequests).toHaveLength(0);
  });

  test("successful mocked login reaches the learner workspace", async ({ page }) => {
    await page.route("**/auth/login", (route) => route.fulfill({
      status: 200,
      headers: { "set-cookie": "cv_access=e2e-session; Path=/; HttpOnly; SameSite=Lax" },
      json: { user: { id: "e2e-user", username: "learner-test", email: "learner@example.test", role: "learner" }, authenticated: true },
    }));
    await page.route("**/my-learning", (route) => route.fulfill({ json: { enrollments: [] } }));
    await page.goto("/login");
    await page.getByLabel("Email").fill("learner@example.test");
    await page.getByLabel("Password").fill("correct-horse-battery");
    await page.getByRole("button", { name: "Sign in" }).click();
    await expect(page).toHaveURL(/\/dashboard$/);
    await expect(page.getByRole("heading", { name: "Welcome back, learner-test" })).toBeVisible();
    await expect(page.getByText("No enrollments yet")).toBeVisible();
  });

  test("successful mocked registration routes to email verification", async ({ page }) => {
    await page.route("**/auth/register", (route) => route.fulfill({
      status: 201,
      json: { message: "Verification required", verification_required: true },
    }));
    await page.goto("/register");
    await page.getByLabel("Username").fill("learner-test");
    await page.getByLabel("Email").fill("learner@example.test");
    await page.getByLabel("Password").fill("correct-horse-battery");
    await page.getByRole("button", { name: "Create account" }).click();
    await expect(page).toHaveURL(/\/verify-email\?email=learner%40example.test$/);
  });

  test("registration enforces username, email and password rules", async ({ page }) => {
    await page.goto("/register");
    await expect(page.getByRole("heading", { name: "Create your account" })).toBeVisible();
    await page.getByLabel("Username").fill("ab");
    await page.getByLabel("Email").fill("bad-email");
    await page.getByLabel("Password").fill("short");
    await page.getByRole("button", { name: "Create account" }).click();
    await expect(page.getByText("Username must be at least 3 characters")).toBeVisible();
    await expect(page.getByText("Enter a valid email")).toBeVisible();
    await expect(page.getByText("Password must be at least 12 characters")).toBeVisible();
  });

  test("login and registration provide reciprocal navigation", async ({ page }) => {
    await page.goto("/login");
    await page.getByRole("link", { name: "Sign up" }).click();
    await expect(page).toHaveURL(/\/register$/);
    await page.getByRole("link", { name: "Sign in" }).click();
    await expect(page).toHaveURL(/\/login$/);
  });
});
