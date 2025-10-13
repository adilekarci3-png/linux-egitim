import os, json, uuid, redis
r = redis.from_url(os.getenv("REDIS_URL","redis://redis:6379/0"))
Q = os.getenv("GO_QUEUE_KEY","sandbox:go")
R = os.getenv("GO_RESULT_PREFIX","sandbox:result:")
jid = uuid.uuid4().hex[:12]
code = """package main
import "fmt"
func main(){ fmt.Println("Merhaba!") }"""
r.lpush(Q, json.dumps({"id": jid, "lang": "go", "code": code, "timeout_ms": 5000}))
print("JOB_ID", jid, "KEY", R+jid)
