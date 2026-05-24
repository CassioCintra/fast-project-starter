# syntax=docker/dockerfile:1
# ─────────────────────────────────────────────────────────────────────────────
# Stage 1 — build: compile and package the application
# ─────────────────────────────────────────────────────────────────────────────
FROM maven:3.9-eclipse-temurin-21-alpine AS builder
WORKDIR /build

# Copy pom.xml first — Docker caches the dependency download layer separately
# from source code. Re-downloading only happens when pom.xml changes.
COPY pom.xml mvnw ./
COPY .mvn .mvn

# Download dependencies with BuildKit cache mount — persists the local Maven
# repository across builds without baking it into the image layer.
RUN --mount=type=cache,target=/root/.m2/repository \
    ./mvnw dependency:go-offline -B -q

# Copy source and build — this layer is only invalidated when src/ changes
COPY src ./src
RUN --mount=type=cache,target=/root/.m2/repository \
    ./mvnw package -DskipTests -B -q

# ─────────────────────────────────────────────────────────────────────────────
# Stage 2 — extract: unpack the layered JAR into separate Docker layers.
# Dependencies (rarely changing) go in earlier layers than application code
# (frequently changing), maximising cache reuse on incremental deploys.
# ─────────────────────────────────────────────────────────────────────────────
FROM eclipse-temurin:21-jre-alpine AS extractor
WORKDIR /extracted
COPY --from=builder /build/target/*.jar app.jar
RUN java -Djarmode=layertools -jar app.jar extract

# ─────────────────────────────────────────────────────────────────────────────
# Stage 3 — runtime: minimal JRE image, non-root user, layered application
# ─────────────────────────────────────────────────────────────────────────────
FROM eclipse-temurin:21-jre-alpine AS runtime

# Non-root user — principle of least privilege
RUN addgroup -S spring && adduser -S spring -G spring

WORKDIR /app
RUN chown spring:spring /app

# Copy layers in order of change frequency (least → most).
# Each COPY is an independent Docker layer; unchanged layers are served
# from cache even when the application layer changes.
COPY --from=extractor --chown=spring:spring /extracted/dependencies ./
COPY --from=extractor --chown=spring:spring /extracted/spring-boot-loader ./
COPY --from=extractor --chown=spring:spring /extracted/snapshot-dependencies ./
COPY --from=extractor --chown=spring:spring /extracted/application ./

USER spring

EXPOSE 8080

# -XX:+UseContainerSupport   → JVM respects cgroup memory limits (on by default in JDK 11+)
# -XX:MaxRAMPercentage=75.0  → heap uses up to 75 % of container memory; leaves room for
#                              metaspace, threads and code cache
# -XX:+ExitOnOutOfMemoryError → crash fast so the orchestrator can restart cleanly
# JarLauncher is used instead of the fat-jar entrypoint to preserve the layered structure
ENTRYPOINT ["java", \
  "-XX:+UseContainerSupport", \
  "-XX:MaxRAMPercentage=75.0", \
  "-XX:+ExitOnOutOfMemoryError", \
  "org.springframework.boot.loader.launch.JarLauncher"]

HEALTHCHECK --interval=15s --timeout=5s --start-period=30s --retries=3 \
  CMD wget -qO- http://localhost:8080/actuator/health || exit 1
