# 0090. Containers run least-privilege

- Status: Accepted
- Date: 2026-12-18

## Context
Skein's images already run as a non-root user and build in stages. The
containers around them still had the runtime's defaults: every default
capability, a writable root filesystem, and privilege escalation allowed.
Base images were tags, so a rebuild could pull different bytes. CI published
images with no vulnerability scan, SBOM or signature. The Kubernetes workers
run privileged, because a hostPath mount alone does not let a container open
a device.

## Decision
1. **Compose containers drop everything they do not use.** Skein, speech and
   the scanner extend `docker/hardened.yaml`: read-only root, no capabilities,
   `no-new-privileges`, Docker's default seccomp profile, and a `/tmp` tmpfs.
   Postgres keeps the five capabilities its entrypoint needs.
2. **Workers run read-only and non-root.** Both worker manifests set
   `runAsNonRoot`, uid and gid 1000 and `readOnlyRootFilesystem`, with
   `emptyDir` volumes for `/tmp` and `/config`.
3. **Workers stay privileged for now.** A device plugin that hands out the
   RK3588 and Intel device nodes replaces `privileged` once it encodes on
   one node. That change gets its own ADR.
4. **Bases are pinned by digest.** Dependabot proposes new digests and
   action commits each week.
5. **CI scans, describes and signs.** Each built image is scanned with Trivy,
   pinned by digest. A critical vulnerability with a fix stops the run before
   any tag moves. Trivy writes a CycloneDX SBOM. After tagging, cosign signs
   each multi-arch index keylessly and attaches the SBOM to each
   per-architecture image as a signed attestation.

## Consequences
- A compromised Skein process on a compose host cannot write to the image,
  gain capabilities or escalate through a setuid binary.
- Under `privileged`, the workers' seccomp and capability settings have no
  effect. Only the read-only root and the non-root user apply.
- An image whose base gains a fixable critical vulnerability does not
  publish until a Dependabot digest bump or a package fix lands.
- Anyone can check an image with `cosign verify`, using the workflow
  identity of this repository's `images.yml`.
- A Trivy or cosign outage stops or reddens a run. Signing runs after
  tagging, so a signing failure leaves the new tags published.
- The built-in TMDB and fanart.tv keys stay in the binary, as Jellyfin and
  Emby ship theirs. `strings` on the image shows them.
- Rootless Docker and rootless containerd on the hosts are out of scope.
