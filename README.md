# API Asset Discovery - Pattern Examples Repository

This repository contains comprehensive examples of **every pattern** supported by API Asset Discovery feature.

## 🎯 Purpose

Demonstrates all extraction patterns across different sources, frameworks, and languages with unique API endpoints to test deduplication, priority handling, and edge cases.

## 📁 Repository Structure

```
api-asset-discovery-patterns/
├── 1-iac/                  # Priority 1: Infrastructure as Code
├── 2-swagger/              # Priority 2: API Specifications
├── 3-python/               # Priority 3: Python Frameworks
├── 4-javascript/           # Priority 3: JavaScript Frameworks
├── 5-typescript/           # Priority 3: TypeScript Frameworks
├── 6-java/                 # Priority 3: Java Spring Boot
└── 7-go/                   # Priority 3: Go Frameworks
```

## 🔍 How to Navigate

### 1. IaC Examples (Priority 1)
📂 **Directory**: `1-iac/`

| File | Framework | Endpoints | Notes |
|------|-----------|-----------|-------|
| `serverless.yml` | AWS Serverless Framework | `/products`, `/products/{id}` | HTTP and HTTPApi events |
| `sam-template.yaml` | AWS SAM | `/products/search`, `/products/categories` | API Gateway events |
| `terraform-api.tf` | Terraform | `/products/analytics` | API Gateway resources |

**Test**: These claim fingerprints first and prevent P2/P3 from duplicating

---

### 2. Swagger/OpenAPI Examples (Priority 2)
📂 **Directory**: `2-swagger/`

| File | Format | Endpoints | Notes |
|------|--------|-----------|-------|
| `openapi.yaml` | YAML | `/orders`, `/orders/{id}`, `/orders/{id}/items` | OpenAPI 3.0 |
| `swagger.json` | JSON | `/orders/status`, `/orders/tracking` | Swagger 2.0 |

**Test**: Claims fingerprints if P1 didn't, prevents P3 duplication

---

### 3. Python Examples (Priority 3)
📂 **Directory**: `3-python/`

| File | Framework | Endpoints | Patterns Tested |
|------|-----------|-----------|-----------------|
| `flask_routes.py` | Flask | `/customers/*` | `@app.get()`, `@app.post()`, `@app.route()` |
| `fastapi_routes.py` | FastAPI | `/inventory/*` | `@app.get()`, `@app.post()`, `@app.put()`, `@app.delete()` |

**Patterns Covered**:
- ✅ `@app.get('/path')`
- ✅ `@app.post('/path')`
- ✅ `@app.route('/path', methods=['GET'])`
- ❌ Django `path()` - DISABLED (no method info)
- ❌ Lambda `event['path']` - DISABLED (false positives)

---

### 4. JavaScript Examples (Priority 3)
📂 **Directory**: `4-javascript/`

| File | Framework | Endpoints | Patterns Tested |
|------|-----------|-----------|-----------------|
| `express_routes.js` | Express | `/payments/*` | `app.get()`, `router.post()`, etc. |
| `koa_routes.js` | Koa | `/shipments/*` | `router.get()`, `router.post()` |

**Patterns Covered**:
- ✅ `app.get('/path')`
- ✅ `router.post('/path')`
- ✅ Lambda route map: `'GET /path': handler`

---

### 5. TypeScript Examples (Priority 3)
📂 **Directory**: `5-typescript/`

| File | Framework | Endpoints | Patterns Tested |
|------|-----------|-----------|-----------------|
| `express_routes.ts` | Express (TS) | `/reviews/*` | Same as JS Express with type safety |

**Patterns Covered**: Same as JavaScript patterns

---

### 6. Java Spring Boot Examples (Priority 3)
📂 **Directory**: `6-java/`

| File | Framework | Endpoints | Edge Cases Tested |
|------|-----------|-----------|-------------------|
| `SpringController.java` | Spring Boot | `/analytics/*` | Path concatenation, class + method paths |

**Patterns Covered**:
- ✅ `@RequestMapping("/base")` + `@GetMapping("/path")` → `/base/path`
- ✅ `@GetMapping`, `@PostMapping`, `@PutMapping`, `@DeleteMapping`, `@PatchMapping`
- ✅ Missing base path → use method path only
- ✅ Missing method path → use base path only

**Edge Cases**:
- Class-level base path + method path concatenation
- `path=` vs `value=` attribute handling
- Multiple slash normalization

---

### 7. Go Examples (Priority 3)
📂 **Directory**: `7-go/`

| File | Framework | Endpoints | Patterns Tested |
|------|-----------|-----------|-----------------|
| `gin_routes.go` | Gin | `/notifications/*` | `r.GET()`, `r.POST()` |
| `echo_routes.go` | Echo | `/reports/*` | `e.GET()`, `e.POST()` |

**Patterns Covered**:
- ✅ `r.GET("/path", handler)`
- ✅ `e.POST("/path", handler)`
- ✅ Lambda switch: `case "GET /path":`

---

## 🧪 Testing Scenarios

### Deduplication Test
Each framework uses **unique API paths** to avoid fingerprint collision:
- Products → IaC
- Orders → Swagger
- Customers → Flask
- Inventory → FastAPI
- Payments → Express
- Shipments → Koa
- Reviews → TypeScript
- Analytics → Spring Boot
- Notifications → Gin
- Reports → Echo

### Priority Test
If you add same endpoint to multiple sources:
1. P1 (IaC) wins
2. P2 (Swagger) used if no P1
3. P3 (Code) used if no P1/P2

### Edge Case Tests
- **Spring concatenation**: `/analytics` base + `/users` method → `/analytics/users`
- **Parameter normalization**: `{id}`, `:id`, `<int:id>` → all normalize to `{}`
- **Proxy routes**: `{proxy+}` captured from IaC

---

## 🚀 Expected Extraction Results

When you run API Asset Discovery on this repository, you should extract:

| Source | Count | Methods |
|--------|-------|---------|
| **IaC** | 5 | GET, POST, ANY |
| **Swagger** | 5 | GET, POST, PUT, DELETE |
| **Python** | 10 | GET, POST, PUT, DELETE |
| **JavaScript** | 8 | GET, POST, PUT, DELETE |
| **TypeScript** | 4 | GET, POST |
| **Java** | 6 | GET, POST, PUT, DELETE |
| **Go** | 8 | GET, POST, PUT, DELETE |
| **TOTAL** | **~46 endpoints** | All unique |

---

## ✅ Validation Checklist

- [ ] All endpoints have unique paths (no fingerprint collision)
- [ ] All HTTP methods covered (GET, POST, PUT, DELETE, PATCH)
- [ ] All frameworks represented
- [ ] Spring path concatenation working
- [ ] Parameter normalization working
- [ ] No false positives from comments/test files
- [ ] Priority system working (P1 > P2 > P3)

---

## 📖 For Product Managers

**What this demonstrates**:
1. API Asset Discovery extracts endpoints from **7 different sources**
2. Supports **10+ frameworks** across 4 languages
3. **Zero duplicates** through fingerprint deduplication
4. **Priority system** ensures IaC truth wins
5. **Edge cases** like Spring concatenation handled correctly

**Navigation**:
- Start with `1-iac/` to see highest priority sources
- Move through `2-swagger/` to see documented APIs
- Explore `3-python/` through `7-go/` to see code-based extraction
- Each directory shows different framework patterns

**Key Value**:
- **Comprehensive coverage**: Finds APIs wherever they're defined
- **Zero duplicates**: Smart deduplication across sources
- **Accurate extraction**: Framework-specific parsers for precision
