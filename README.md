# fast-project-starter

Ready-to-use project scaffolds for common stacks. Copy the starter you need, rename the module, and start building.

## Available starters

| Starter               | Stack                                                       | Language   | Version                  |
|-----------------------|-------------------------------------------------------------|------------|--------------------------|
| `spring-boot-starter` | Spring Boot + JPA + Flyway + Security                       | Java       | Boot 4.0.6, Java 21      |
| `quarkus-starter`     | Quarkus + Panache + Flyway + OIDC + OpenAPI                 | Java       | Quarkus 3.35.1, Java 21  |
| `react-starter`       | React + Vite + React Router + Zustand + Axios               | TypeScript | React 19.2, Vite 8       |
| `angular-starter`     | Angular + HttpClient + Signals + OnPush                     | TypeScript | Angular 21.2.14          |
| `next-starter`        | Next.js + App Router + Server Components + fetch API        | TypeScript | Next.js 16.2.6, React 19 |
| `gin-starter`         | Gin + pgx/v5 + golang-migrate + godotenv                    | Go         | Gin 1.12.0, Go 1.24      |

---

## spring-boot-starter

```bash
cp -r spring-boot-starter my-service
cd my-service
# Edit pom.xml: groupId, artifactId, name
# Edit application.yml: spring.application.name
./mvnw spring-boot:run
```

**Structure:**
```
src/main/java/com/example/app/
├── controller/   # REST controllers
├── service/      # Business logic
├── repository/   # Spring Data repositories
├── domain/       # Entities and value objects
└── config/       # Security, beans, etc.
```

---

## quarkus-starter

```bash
cp -r quarkus-starter my-service
cd my-service
# Edit pom.xml: groupId, artifactId
# Edit application.properties: quarkus.application.name
./mvnw quarkus:dev
```

**Structure:**
```
src/main/java/com/example/app/
├── resource/     # JAX-RS resources (REST endpoints)
├── service/      # Business logic
├── repository/   # Panache repositories
└── domain/       # Entities and value objects
```

---

## react-starter

```bash
cp -r react-starter my-app
cd my-app
cp .env.example .env
npm install
npm run dev
```

**Structure:**
```
src/
├── components/
│   ├── ui/       # Reusable UI components
│   └── layout/   # Page layout components
├── pages/        # Route-level components
├── hooks/        # Custom React hooks
├── services/     # API calls (axios instance)
├── store/        # Zustand stores
├── types/        # TypeScript types and interfaces
└── utils/        # Helper functions
```

---

## gin-starter

```bash
cp -r gin-starter my-service
cd my-service
# Edit go.mod: module name
cp .env.example .env
go mod tidy
go run ./cmd/server
```

**Structure:**
```
.
├── cmd/server/       # Entrypoint
├── internal/
│   ├── config/       # Env loading
│   ├── handler/      # HTTP handlers
│   ├── middleware/   # Logger, CORS, auth
│   ├── service/      # Business logic
│   ├── repository/   # DB access
│   └── domain/       # Structs and interfaces
├── pkg/response/     # Shared HTTP response helpers
└── db/migration/     # SQL migration files
```

---

## angular-starter

```bash
cp -r angular-starter my-app
cd my-app
npm install
npm start
```

**Structure:**
```
src/app/
├── core/
│   ├── interceptors/   # Auth interceptor (JWT + 401 handling)
│   ├── guards/         # Route guards
│   └── services/       # ApiService — typed HTTP wrapper
├── shared/
│   ├── components/     # Reusable standalone components
│   └── pipes/          # Shared pipes
├── features/           # Feature modules (lazy-loaded routes)
├── app.component.ts    # Root component (RouterOutlet only)
├── app.config.ts       # provideRouter, provideHttpClient, interceptors
└── app.routes.ts       # Lazy-loaded route definitions
```

---

## next-starter

```bash
cp -r next-starter my-app
cd my-app
cp .env.example .env.local
npm install
npm run dev
```

**Structure:**
```
src/
├── app/
│   ├── (home)/         # Route group — home page (Server Component)
│   ├── api/ping/       # Route handler — GET /api/v1/ping smoke test
│   └── layout.tsx      # Root layout with metadata
├── components/
│   ├── ui/             # Reusable UI components
│   └── layout/         # Layout components (header, footer, etc.)
├── lib/
│   └── api.ts          # Typed fetch wrapper with auth and error handling
├── hooks/              # Custom React hooks
├── types/              # TypeScript types and interfaces
└── styles/
    └── globals.css     # Global styles
```

---

- All starters expose `GET /api/v1/ping` as a smoke test endpoint
- Database migrations use **Flyway** (Java) or **golang-migrate** (Go)
- Environment variables follow the same naming: `DB_HOST`, `DB_PORT`, `DB_NAME`, `DB_USER`, `DB_PASSWORD`, `PORT`
- Java starters include **JaCoCo** configured for coverage reporting
- React starter includes **Vitest** + **Testing Library** configured and ready
