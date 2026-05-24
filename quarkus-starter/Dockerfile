# syntax=docker/dockerfile:1
# ─────────────────────────────────────────────────────────────────────────────
# Stage 1 — build: compile and package the Quarkus application (JVM mode)
# For native mode, replace this stage with a GraalVM builder — see comment below.
# ─────────────────────────────────────────────────────────────────────────────
FROM maven:3.9-eclipse-temurin-21-alpine AS builder
WORKDIR /build

COPY pom.xml mvnw ./
COPY .mvn .mvn

RUN --mount=type=cache,target=/root/.m2/repository \
    ./mvnw dependency:go-offline -B -q

COPY src ./src

RUN --mount=type=cache,target=/root/.m2/repository \
    ./mvnw package -DskipTests -B -q

# ─────────────────────────────────────────────────────────────────────────────
# Stage 2 — runtime: Quarkus fast-jar layout on a minimal JRE
#
# Quarkus produces a "fast-jar" by default under target/quarkus-app/.
# Its internal structure is already layered:
#   lib/         → all dependencies (rarely change)
#   quarkus/     → Quarkus framework classes (change on version bumps)
#   app/         → application classes (change on every build)
#   quarkus-run.jar → thin launcher (tiny, changes rarely)
# Copying each sub-directory as a separate COPY instruction turns them into
# independent Docker layers, maximising cache reuse between deployments.
# ─────────────────────────────────────────────────────────────────────────────
FROM eclipse-temurin:21-jre-alpine AS runtime

RUN addgroup -S quarkus && adduser -S quarkus -G quarkus

WORKDIR /app
RUN chown quarkus:quarkus /app

# lib/  — dependencies; only invalidated when pom.xml changes
COPY --from=builder --chown=quarkus:quarkus /build/target/quarkus-app/lib ./lib
# quarkus/ — framework; invalidated on Quarkus version bump
COPY --from=builder --chown=quarkus:quarkus /build/target/quarkus-app/quarkus ./quarkus
# app/  — application code; invalidated on every source change
COPY --from=builder --chown=quarkus:quarkus /build/target/quarkus-app/app ./app
# launcher — tiny, rarely changes
COPY --from=builder --chown=quarkus:quarkus /build/target/quarkus-app/quarkus-run.jar ./quarkus-run.jar

USER quarkus

EXPOSE 8080
# Management port (health + metrics) — only accessible inside the cluster
EXPOSE 9000

ENTRYPOINT ["java", \
  "-XX:+UseContainerSupport", \
  "-XX:MaxRAMPercentage=75.0", \
  "-XX:+ExitOnOutOfMemoryError", \
  "-jar", "quarkus-run.jar"]

HEALTHCHECK --interval=15s --timeout=5s --start-period=30s --retries=3 \
  CMD wget -qO- http://localhost:9000/q/health/ready || exit 1

# For native image compilation with GraalVM/Mandrel, see Dockerfile.native
