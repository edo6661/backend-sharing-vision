INSERT INTO posts (Title, Content, Category, Status)
SELECT seed.Title, seed.Content, seed.Category, seed.Status
FROM (
    SELECT
        'Designing Reliable REST APIs with Go and Gin' AS Title,
        'Building reliable HTTP services in Go starts with clear routing, explicit error handling, and predictable JSON contracts. Separating handlers, business rules, and database queries keeps each layer focused and easy to test without spinning up external dependencies.' AS Content,
        'Backend' AS Category,
        'publish' AS Status
    UNION ALL
    SELECT
        'Zero-Downtime Schema Migrations in MySQL 8.4',
        'Database schema changes in production require careful planning to avoid table locks and broken queries. Using versioned SQL migration files with explicit up and down scripts makes every deployment repeatable and gives teams a clear rollback path when issues appear.' AS Content,
        'Database',
        'publish'
    UNION ALL
    SELECT
        'Structuring React Applications for Long-Term Maintainability',
        'As a frontend codebase grows, grouping files by responsibility—pages, reusable UI components, hooks, and API clients—prevents monolithic components from forming. Keeping data fetching and error parsing inside a dedicated service layer simplifies every page component.' AS Content,
        'Frontend',
        'publish'
    UNION ALL
    SELECT
        'Practical Pagination Patterns for Web Tables and Feeds',
        'Offset-based pagination paired with a total item count header gives users an immediate sense of scale while keeping response payloads small. Combining a consistent page limit with clear next and previous controls makes browsing large lists straightforward on desktop and mobile.' AS Content,
        'Frontend',
        'publish'
    UNION ALL
    SELECT
        'Containerizing Go Services with Multi-Stage Docker Builds',
        'Multi-stage Docker builds keep production images small by compiling the Go binary in a full SDK stage and copying only the static executable and migration assets into a minimal Alpine runtime image. Smaller images transfer faster during deployments and reduce the surface area in production.' AS Content,
        'DevOps',
        'publish'
    UNION ALL
    SELECT
        'Writing Fast Unit Tests for HTTP Handlers in Go',
        'Testing HTTP handlers with the standard httptest package lets you verify status codes, headers, and response bodies in milliseconds. Injecting an in-memory repository behind a small interface removes database setup overhead from everyday CI runs while still exercising the full router.' AS Content,
        'Testing',
        'publish'
    UNION ALL
    SELECT
        'Managing Cross-Origin Requests Safely in Production APIs',
        'Configuring CORS explicitly from environment variables ensures browsers only allow trusted frontend origins to read API responses. Exposing custom headers such as X-Total-Count is essential when client applications rely on response metadata for pagination controls.' AS Content,
        'Backend',
        'publish'
    UNION ALL
    SELECT
        'Choosing Between Offset and Cursor Pagination in SQL',
        'Offset pagination works well for administrative dashboards where jumping to arbitrary page numbers matters. For high-throughput infinite feeds, cursor pagination avoids scanning skipped rows and stays consistent even when new records are inserted between requests.' AS Content,
        'Database',
        'publish'
    UNION ALL
    SELECT
        'Serving Single-Page Applications Behind Nginx',
        'A production Nginx configuration for a React single-page application needs a fallback to index.html so deep links and browser refreshes resolve cleanly. Adding immutable cache headers for hashed asset bundles improves repeat load times without risking stale code.' AS Content,
        'DevOps',
        'publish'
    UNION ALL
    SELECT
        'Clean Error Boundaries and Form Validation in TypeScript',
        'Mapping structured backend field errors directly to form inputs gives users immediate, actionable feedback without cluttering the screen. Using typed error classes on the client helps distinguish network interruptions from validation responses and missing resources.' AS Content,
        'Frontend',
        'publish'
    UNION ALL
    SELECT
        'Decoupling Business Logic from Framework Code',
        'Keeping framework types like Gin contexts out of service packages makes domain rules portable and straightforward to unit test. When validation and status transitions live in plain Go functions, changing transport layers or adding CLI commands later requires minimal rework.' AS Content,
        'Architecture',
        'publish'
    UNION ALL
    SELECT
        'Graceful Shutdown for Go HTTP Servers in Containers',
        'Handling SIGINT and SIGTERM signals properly allows an API server to finish in-flight requests before closing database connections. During rolling container updates, graceful shutdown prevents dropped client connections and incomplete writes.' AS Content,
        'Backend',
        'publish'
    UNION ALL
    SELECT
        'Notes on Indexing Frequently Filtered Columns in MySQL',
        'Adding targeted indexes on status and timestamp columns can significantly reduce query latency as a table grows past tens of thousands of rows. Before adding every possible index, measure real query plans with EXPLAIN to balance read speed against write overhead.' AS Content,
        'Database',
        'draft'
    UNION ALL
    SELECT
        'Improving Keyboard Navigation in Data Tables',
        'Consistent focus outlines, clear button labels, and logical tab order make administrative tables comfortable to operate without a mouse. Inline confirmation prompts for destructive actions also help prevent accidental deletions during fast keyboard workflows.' AS Content,
        'Frontend',
        'draft'
    UNION ALL
    SELECT
        'Automating Container Deployments with GitHub Actions',
        'Building and tagging container images on every merge to main gives teams a traceable artifact history in the container registry. Separating build verification in CI from deployment steps in CD keeps pull request checks fast and focused.' AS Content,
        'DevOps',
        'draft'
    UNION ALL
    SELECT
        'Legacy Endpoint Deprecation Checklist for Internal APIs',
        'Before retiring an older API route, track active consumers through access logs and provide clear migration timelines. Maintaining backward compatibility during a short transition window prevents sudden client failures when rolling out breaking changes.' AS Content,
        'Architecture',
        'thrash'
    UNION ALL
    SELECT
        'Drafting Smoke Test Scripts for Local Development',
        'A lightweight smoke test script that checks health endpoints, creates a sample record, and verifies list pagination catches integration mismatches early. Running these checks after container startup gives quick confidence before opening the browser.' AS Content,
        'Testing',
        'thrash'
) AS seed
WHERE NOT EXISTS (SELECT 1 FROM posts LIMIT 1);
