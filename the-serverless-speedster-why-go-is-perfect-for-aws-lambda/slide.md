---
title: "The Serverless Speedster: Why Go is Perfect For AWS Lambda"
author: "Phuengton Chummuel"
date: November 06 2025
paging: Slide %d / %d
---

# The Serverless Speedster

## Why Go is Perfect For AWS Lambda

**Phuengton Chummuel**

---

# Today's Journey 🗺️

1. Lambda's Cost Model (Why It Matters)
2. What Makes Go Special
3. Live Benchmark: Go vs Node.js vs ???
4. The Sweet Spot Analysis
5. Getting Started

**Reference**: <https://aws.amazon.com/lambda/pricing/>

---

# Lambda Pricing: The Foundation 💰

**You pay for two things:**

- **Requests**: $0.20 per 1 million requests
- **Duration**: Memory (GB) × Time (seconds) × $0.0000166667

**Critical**: You pay for CONFIGURED memory, not used memory

**Free Tier**: 1M requests + 400,000 GB-seconds/month

**Reference**: <https://aws.amazon.com/lambda/pricing/>

---

# The Cost Reality 💡

**Same function, different languages:**

| Language   | Memory | Duration | Cost (10M req) |
| ---------- | ------ | -------- | -------------- |
| Language A | 256MB  | 500ms    | $22.83         |
| Language B | 128MB  | 200ms    | $6.17          |

**Saving potential up to 3x 🚀**

**Reference**: <https://calculator.aws/#/estimate?id=e256b2d2835da3b1fa6c80566f04c0f83813883d>

---

# What Makes a Language Lambda-Perfect? 🎯

**Three key factors:**

1. **Fast Cold Starts** - Initial invocation speed
2. **Low Memory Footprint** - Directly affects cost
3. **Quick Execution** - Less billable time

**Plus: Developer Experience**

**Reference**: <https://docs.aws.amazon.com/lambda/latest/dg/lambda-runtime-environment.html>

---

# Why Go? 🎭

**Designed at Google for cloud infrastructure:**

- Compiles to native code (no JIT warmup)
- Single static binary (fast initialization)
- Minimal runtime overhead
- Fast compilation (~seconds)
- Simple, readable syntax

**Reference**: <https://go.dev/doc/faq#What_is_the_purpose_of_the_project>

---

# Go's Lambda Advantages ⚡

**Speed**: 50-100ms cold starts (2x faster than Node.js)

**Memory**: 20-35MB base, 8-15MB binaries

**Cost**: Can run at 128-256MB (vs 512MB+ for Node.js)

**Developer Experience**: Simple, type-safe, great tooling

**AWS Support**: Official support via provided.al2023 (OS-only runtime)

**Reference**: <https://docs.aws.amazon.com/lambda/latest/dg/lambda-golang.html>

---

# Real Go Lambda Code 💻

```go
package main

import (
    "context"
    "github.com/aws/aws-lambda-go/lambda"
    "fmt"
)

type Request struct {
    Name string `json:"name"`
}

func handler(ctx context.Context, req Request) (string, error) {
    return fmt.Sprintf("Hello, %s!", req.Name), nil
}

func main() {
    lambda.Start(handler)
}
```

**Simple, type-safe, production-ready**

---

# Who Benefits from Go? 🏢

**CPU-Intensive workloads where Go shines:**

📄 **Document Generation**

- PDF invoices, reports, certificates
- Excel reports with calculations

🖼️ **Media Processing**

- Image thumbnails, watermarks, resizing
- Video transcoding chunks

🔐 **Data Processing & Security**

- Large CSV/JSON transformations
- Encryption, hashing, JWT signing
- Log parsing and aggregation

---

# The Benchmark: Fibonacci 📊

**CPU-Intensive Task**: Computing Fibonacci numbers recursively

**Why This Matters**:

- Pure computation (not I/O bound)
- Shows language efficiency
- Representative of processing workloads

**Same code logic in all three languages**

**All running on**: 128MB memory, arm64 (Graviton2)

**Reference**: Demo code in `/demo` folder

---

# Benchmark Setup 🔧

**Test Parameters:**

```json
{
  "iterations": 10,
  "numbers": [25, 30, 35]
}
```

**Calculates**: Fibonacci(25), Fib(30), Fib(35) × 10 iterations = 30 computations

**Deployed with**: AWS SAM, arm64 architecture, 128MB memory

**Measured**: Execution time, cold starts, warm starts

---

# Results: Execution Time ⏱️

**Fibonacci(35) × 30 computations:**

| Iteration | Node.js (baseline) | Go (4x faster) | Rust (5.5x faster) |
| --------- | ------------------ | -------------- | ------------------ |
| 1         | ~26,783ms          | ~6,502ms       | ~4803ms            |
| 2         | ~26,809ms          | ~6,484ms       | ~4781ms            |
| 3         | ~26,832ms          | ~6,489ms       | ~4808ms            |

**Go is massively faster than Node.js for CPU-intensive tasks!**

---

# Results: Cold Start Time ❄️

**Initial invocation:**

| Iteration | Node.js (baseline) | Go (2.2x faster) | Rust (8.7x faster) |
| --------- | ------------------ | ---------------- | ------------------ |
| 1         | ~133ms             | ~59ms            | ~14ms              |
| 2         | ~105ms             | ~51ms            | ~13ms              |
| 3         | ~131ms             | ~50ms            | ~14ms              |

**Go is 2.2x faster cold start than Node.js**

**Reference**: Measured via Lambda Init Duration metric

---

# Results: Memory Usage 💾

**Deployed package sizes:**

| Runtime | Package Size | Base Memory |
| ------- | ------------ | ----------- |
| Node.js | ~833 kB      | ~78MB       |
| Go      | ~5.3 MB      | ~19MB       |
| Rust    | ~574 kB      | ~15MB       |

**All running successfully at 128MB memory**

---

# Cost Comparison: Our Benchmark 💰

**Scenario**: 10M requests/month, 6.5s avg (Go), 128MB memory

| Runtime | Duration | Monthly Cost | Annual Cost |
| ------- | -------- | ------------ | ----------- |
| Node.js | 26.8s    | $560.33      | $6,723.96   |
| Go      | 6.5s     | $137.42      | $1,649.04   |
| Rust    | 4.8s     | $102.00      | $1,224.00   |

**Go saves $5,074/year vs Node.js (~75% savings)**

**Reference**: <https://calculator.aws/#/estimate?id=64fe8da7656ae9581bed5e41dffeacc29949081c>

---

# But What About Development Time? ⏰

**Fair comparison:**

| Runtime | Dev Speed | Learning Curve | Ecosystem |
| ------- | --------- | -------------- | --------- |
| Node.js | ⚡⚡⚡    | Easy           | Huge      |
| Go      | ⚡⚡      | Moderate       | Good      |
| Rust    | ⚡        | Steep          | Growing   |

**Go balances productivity with performance**

---

# The Sweet Spot Analysis 🎯

```
Performance →
    │
    │                           ★ Rust (fastest)
    │               ★ Go (sweet spot)
    │   ★ Node.js (easiest)
    │
    └──────────────────────→ Developer Effort
```

**Go gives you:**

- 85% of Rust's performance
- 40% of Rust's complexity
- 70-85% cost savings vs Node.js

---

# When to Choose Each 🤔

**Node.js:**
✅ Team is primarily JavaScript/TypeScript
✅ Rapid prototyping priority
✅ I/O-bound workloads (APIs, CRUD)

**Go:**
✅ CPU-intensive processing
✅ Cost optimization matters
✅ Balance of speed & simplicity
✅ New projects

**Rust:**
✅ Maximum performance critical
✅ Team has Rust expertise
✅ Every millisecond counts

---

# Migration Strategy 🔄

**Pragmatic approach:**

1. **Identify hot paths** - Use CloudWatch to find expensive functions
2. **Start small** - Rewrite one CPU-intensive function
3. **Measure impact** - Compare before/after costs
4. **Iterate** - Expand if ROI is positive
5. **Keep what works** - Don't rewrite everything

---

# Deployment: It's Easy! 🚀

**AWS SAM template:**

```yaml
TechTalkGoFunction:
  Type: AWS::Serverless::Function
  Properties:
    CodeUri: go/
    Handler: bootstrap
    Runtime: provided.al2023
    Architectures:
      - arm64 # Graviton2 = up to 34% better price-performance!
    MemorySize: 128
```

**Build**: `GOOS=linux GOARCH=arm64 go build -o bootstrap`

**Deploy**: `sam deploy`

**Reference**: <https://docs.aws.amazon.com/serverless-application-model/>

---

# Getting Started Today 🚀

**Your action plan:**

1. **Learn basics** - Go Tour (tour.golang.org) takes 2 hours
2. **Clone demo** - Run our Fibonacci benchmark yourself
3. **Deploy & measure** - See real performance in your account
4. **Compare costs** - Check CloudWatch metrics
5. **Try one function** - Rewrite something CPU-intensive

**Demo code**: Check `/demo` folder in this repo

---

# Key Takeaways 🎯

1. **Lambda cost = Memory × Time** - Language efficiency matters
2. **Go is 4x faster than Node.js** for CPU-intensive tasks (our benchmark)
3. **Go saves 70-85%** on compute costs for these workloads
4. **Cold starts 2-3x faster** than Node.js
5. **Simple, maintainable code** - not sacrificing DX for performance
6. **The sweet spot** - Balance of speed, cost, and productivity

**Always measure your specific workload!**

---

# The Demo Numbers 📊

**What we proved today:**

| Metric      | Node.js | Go     | Rust   | Go Advantage     |
| ----------- | ------- | ------ | ------ | ---------------- |
| Execution   | ~26.8s  | ~6.5s  | ~4.8s  | **4x faster**    |
| Cold Start  | ~123ms  | ~53ms  | ~14ms  | **2.2x faster**  |
| Memory      | ~78MB   | ~19MB  | ~15MB  | **4x less**      |
| Annual Cost | $6,724  | $1,649 | $1,224 | **$5,074 saved** |

**10M requests/month, 128MB memory**

---

# Thank You! 🙏

**Questions?**

**Key Message**: Go is the sweet spot for Lambda - balancing performance, cost, and developer experience.

**This presentation**: <https://github.com/PeteChu/talks/tree/main/the-serverless-speedster-why-go-is-perfect-for-aws-lambda>
