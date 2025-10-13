import os, json, time, uuid, redis

r = redis.from_url(os.getenv("REDIS_URL","redis://redis:6379/0"))
Q = os.getenv("GO_QUEUE_KEY","sandbox:go")
R = os.getenv("GO_RESULT_PREFIX","sandbox:result:")

code = r'''
package main
import "fmt"
func main(){ fmt.Println("Merhaba, Docker Sandbox!") }
'''

job_id = uuid.uuid4().hex[:12]
payload = {"id": job_id, "lang": "go", "code": code, "timeout_ms": 3000}

r.lpush(Q, json.dumps(payload))
print("Job:", job_id)

key = R + job_id
for _ in range(40):
    if r.exists(key):
        data = {k.decode(): v.decode() for k,v in r.hgetall(key).items()}
        print("RESULT:", data)
        break
    time.sleep(0.2)
else:
    print("Timeout: no result")
