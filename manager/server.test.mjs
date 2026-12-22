import { test } from "node:test";
import assert from "node:assert/strict";
import { createServer } from "node:http";
import { once } from "node:events";

// 관리 화면의 해시 파일과 업로드 전달 경로를 확인한다.
test("관리 화면 제공 및 업로드 전달", async () => {
  const backend = createServer((req, res) => {
    assert.equal(req.url, "/api/songs");
    assert.equal(req.method, "POST");
    const chunks = [];
    req.on("data", (chunk) => chunks.push(chunk));
    req.on("end", () => {
      assert.equal(Buffer.concat(chunks).toString(), "test upload");
      res.writeHead(202, { "content-type": "application/json" });
      res.end('{"job_id":"test"}');
    });
  });
  backend.listen(0, "127.0.0.1");
  await once(backend, "listening");
  process.env.MANAGER_PORT = "0";
  process.env.MUSIC_API_URL = `http://127.0.0.1:${backend.address().port}`;
  const { server: manager } = await import("./dist/server.js");
  try {
    if (!manager.listening) await once(manager, "listening");
    const base = `http://127.0.0.1:${manager.address().port}`;
    const page = await (await fetch(`${base}/`)).text();
    const script = page.match(/\/app\.[a-f0-9]{12}\.js/)[0];
    assert.equal((await fetch(`${base}${script}`)).status, 200);
    const response = await fetch(`${base}/api/songs`, {
      method: "POST",
      body: "test upload",
    });
    assert.equal(response.status, 202);
    assert.equal((await response.json()).job_id, "test");
  } finally {
    manager.close();
    backend.close();
  }
});
