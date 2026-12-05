# 06 — Course content and assessment engine

## Curriculum hierarchy

Course → published course version → modules → lessons and assessments. Each published version has stable ordering and immutable child versions. Draft edits are isolated until publication.

## Lesson types

Launch types: `READING`, `ARTICLE`, `TUTORIAL`, `CODE`, `RESOURCE`, `KNOWLEDGE_CHECK`. A lesson may contain multiple structured blocks. Video may be represented as an optional resource/block later; do not make it a default lesson type or require video hosting for launch.

## Content JSONB contract

Use a versioned envelope:

```json
{
  "schemaVersion": 1,
  "blocks": [
    { "id": "uuid", "type": "heading", "level": 2, "text": "Introduction" },
    { "id": "uuid", "type": "paragraph", "text": "Lesson text..." },
    { "id": "uuid", "type": "callout", "variant": "info", "text": "Important concept" },
    { "id": "uuid", "type": "code", "language": "go", "code": "fmt.Println(\"Hello\")" },
    { "id": "uuid", "type": "image", "assetId": "uuid", "alt": "Diagram" },
    { "id": "uuid", "type": "resource", "resourceId": "uuid" }
  ]
}
```

Validate server-side against a JSON Schema or typed Go validators. Reject unknown block types, oversized payloads, unsafe URLs and unowned asset IDs. Store binary files in object storage; database stores metadata and storage keys. Published content versions are immutable.

## Assessment types

Launch: single-choice, multi-select, true/false, short-answer (manual grading only if explicitly enabled). Each assessment version defines pass percentage, attempt limit, time limit (optional), randomisation policy, disclosure policy and required/optional status.

Separate `assessment_questions` and `assessment_options` from `assessment_answer_keys`. Learner endpoints must use a dedicated projection that excludes answer keys, correct flags, grading rubrics and private feedback. Grading happens server-side. Preserve attempt-to-version linkage forever.

## Attempt state

`IN_PROGRESS`, `SUBMITTED`, `GRADED`, `EXPIRED`, `VOIDED`. Enforce owner access, allowed attempt count, time limit and one final submission. A submitted attempt is immutable except for audited manual grading/voiding. Store answer values as structured JSON but validate them against the question type.

## Completion rules

A course version defines required lesson and assessment requirements. Completion is satisfied when all required lessons are complete and all required assessments have at least one passing graded attempt. Course policy may support weighted scores later, but launch default should be deterministic and explainable. Completion evaluation is server-side and transactionally creates a durable completion record.
