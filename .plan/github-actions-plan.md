# GitHub Actions CI/CD Plan

## Workflow Graph

```mermaid
graph TD
    A[Push/PR] --> B[docker-build v1<br/>VERSION=SHA]
    A --> C[lint]
    A --> D[test]
    
    B --> E{All jobs pass?}
    C --> E
    D --> E
    
    E -->|No| F[CI Failed]
    E -->|Yes| G{Is main?}
    
    G -->|No| H[CI Complete]
    G -->|Yes| I[bump-version<br/>creates v1.0.0]
    
    I --> J[docker-build v2<br/>VERSION=1.0.0 baked]
    
    J --> K[docker-publish<br/>Push to GHCR]
    H --> K
    
    K --> L[CI Complete]
    
    style B fill:#90EE90
    style C fill:#90EE90
    style D fill:#90EE90
    style I fill:#FFD700
    style J fill:#87CEEB
    style K fill:#87CEEB
```

## Version Storage

The version is stored in **Git tags**, NOT in the codebase:

```
Git Tags (stored in .git/refs/tags/):
v1.0.0  → Points to commit abc123
v1.1.0  → Points to commit def456
v2.0.0  → Points to commit ghi789
```

### How Tags Are Created

1. `bump-version` job analyzes commits since last tag
2. Determines bump type (patch, minor, major)
3. Creates new lightweight tag locally
4. Pushes tag to remote using `GITHUB_TOKEN`

## Version Bump Flow

### First Merge (creates v1.0.0)

```
main: commit-a → commit-b → commit-c (HEAD)
                                └── v1.0.0 tag created
```

### Second Merge (creates v1.1.0)

```
main: commit-a → commit-b → commit-c → commit-d → commit-e → commit-f (HEAD)
                                └── v1.0.0           └── v1.1.0 tag created
```

### Third Merge with BREAKING CHANGE (creates v2.0.0)

```
main: ... → commit-f → commit-g → commit-h (HEAD)
              └── v1.1.0           └── v2.0.0 tag created
```

## Version Increment Rules

| Commit Message | Bump Type | Example |
|----------------|-----------|---------|
| `fix: resolve bug` | Patch | 1.0.0 → 1.0.1 |
| `feat: add endpoint` | Minor | 1.0.0 → 1.1.0 |
| `feat: add endpoint`<br/>`BREAKING CHANGE: API changed` | Major | 1.0.0 → 2.0.0 |

## Job Flow Summary

| Stage | Jobs | Branch | Purpose |
|-------|------|--------|---------|
| 1 | docker-build (v1) + lint + test | All | Verify build, lint, test pass |
| 2 | bump-version | main only | Create version tag |
| 3 | docker-build (v2) | main/develop | Bake version into image |
| 4 | docker-publish | main/develop | Push to GHCR |

## Version Flow in Docker Build

```
Stage 1: docker-build VERSION=sha-abc123 (builds image, doesn't push)
Stage 2: bump-version creates v1.0.0 tag
Stage 3: docker-build VERSION=1.0.0 (bakes version into binary)
Stage 4: docker-publish pushes ghcr.io/repo:1.0.0, latest, 1, 1.0
```

## Dockerfile Changes

```dockerfile
# Build stage
FROM golang:1.24-alpine AS builder

ARG VERSION=dev
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags "-X main.Version=${VERSION}" -o server ./cmd/server

# Runtime stage
FROM alpine:3.19
COPY --from=builder /app/server .
EXPOSE 3000
CMD ["./server"]
```

## Docker Image Tags

| Branch | Tags Generated |
|--------|---------------|
| main | `latest`, `1`, `1.0`, `1.0.0`, `sha-xxx` |
| develop | `sha-xxx` |
| other | `sha-xxx` |

## GitHub Token Permissions

The `GITHUB_TOKEN` automatically has permission to:
- Read repository contents
- Create tags (push to refs/tags/)
- Create releases
- Push Docker images to GHCR

No additional token configuration needed.
