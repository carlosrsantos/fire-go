const assert = require("node:assert/strict")
async function test() {
  const host = process.env.FIRESTORE_EMULATOR_HOST
  if (host !== "127.0.0.1:8080") {
    throw new Error("Use emulators:exec com o Firestore em 127.0.0.1:8080. Consulte docs/WINDOWS.md.")
  }
  const url = "http://" + host + "/v1/projects/demo-firego/databases/(default)/documents/diagnostico/conexao"
  const put = await fetch(url, {method:"PATCH", redirect:"error", headers:{"Content-Type":"application/json"},body:JSON.stringify({fields:{status:{stringValue:"ok"}}})})
  assert.equal(put.status,200)
  const response = await fetch(url, {redirect:"error"})
  assert.equal(response.status,200)
  assert.equal((await response.json()).fields.status.stringValue,"ok")
  console.log("demo-firego / diagnostico/conexao OK")
}
test().catch(err => {
  console.error(err.message)
  process.exitCode = 1
})
