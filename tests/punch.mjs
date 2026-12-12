import test from "node:test";
import assert from "node:assert/strict";
import { mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { GET, POST } from "../app/api/route.ts";
import { dateKey } from "../app/model.ts";

test("JST midnight", () => {
  assert.equal(dateKey(Date.parse("2026-01-01T15:00Z")), "2026-01-02");
});
test("card isolation, transitions and persistence", async (t) => {
  const dir = mkdtempSync(join(tmpdir(), "dakoku-"));
  process.env.DAKOKU_DB = join(dir, "demo.sqlite");
  t.after(() => rmSync(dir, { recursive: true }));
  async function punch(action, status, card = "DEMO-001") {
    const response = await POST(
      new Request("http://localhost/api", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ action, card }),
      }),
    );
    assert.equal(response.status, status);
  }
  await punch(0, 400, "unknown");
  await punch(4, 400);
  await punch(1, 409);
  await punch(0, 200);
  await punch(0, 409);
  await punch(3, 409);
  await punch(2, 200);
  await punch(1, 409);
  await punch(0, 200, "DEMO-002");
  await punch(3, 200);
  await punch(1, 200);
  assert.deepEqual(
    (await GET().json()).records.map((r) => r.action),
    [1, 3, 0, 2, 0],
  );
});
