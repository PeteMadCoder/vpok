# 1. Fix the foundations (do these first)

- run build steps execute on your host machine, not in the package. internal/builder/step.go:96 runs the command with the host's /bin/sh, using the host environment, in the staging folder. A step like apk add imagemagick from the spec would try to install onto your machine. Build steps need to run inside the base distribution: through a chroot or namespace, or inside a build VM, which fits the project's isolation goal better.
- The [base] section is never used. Nothing downloads or creates an Alpine root filesystem, so a built package holds only the copied files plus the agent. The test package's #!/bin/sh script couldn't even start in the guest because there is no /bin/sh. You need a way to fetch or build base layers, checked against a known digest and stored in the content-addressed store.
- Signatures are never checked before running. engine.Run checks that the deploy file fits the package's requirements, but it never verifies the manifest signature or the layer digests. The trust model depends on that check, so add it to the run path (the [package.verify] section of the deploy file).

# 2. Connect what's built: the core loop of deploy → run → stop

- Give the engine a place in vpokd and add endpoints to run, stop, list, delete and stream logs for instances.
- Add the matching CLI commands: deploy -f, run, stop, ps, logs. Also hook up the existing ping and ls code, which no command currently reaches.
- Keep instance state across vpokd restarts. Right now instances exist only in memory.
- Add a control channel between host and agent, such as virtio-vsock. Today the host only gets the serial console log, but the architecture says the agent reports health and exit status. That needs a small, versioned protocol.
- Write an end-to-end test that boots a real VM (QEMU + KVM, skipped when not available). Nothing so far has proven that a package actually boots.

# 3. Finish the deploy spec features

Many sections are documented and parsed but don't do anything at runtime:
- Network: off by default, plus [[network.allow]] rules. QEMU currently gets no network device at all.
- [restart] and [shutdown] policies: the agent and engine don't implement restart.
- Health checks: [service.health] should be reported to the host, which the control channel from section 2 makes possible.
- Resource limits: the PID and disk limits the architecture promises. Only memory and CPUs are set today.
- Secrets: check how they reach the guest. They shouldn't sit in plain text in the instance's working folder.
- Host directory sharing: the architecture says virtio-fs, but the runtime uses 9p. Pick one and update the doc or the code.
- Devices, display and audio: I'd reject these clearly in v1 rather than half-implement them.

# 4. Distribution: install, publish and update

- A registry client: push and pull content-addressed blobs, with resumable transfers.
- vpok install (fetch and verify), vpok publish, vpok update (with rollback).
- Garbage collection in the store: CASStore.GC exists, but nothing calls it and nothing tracks which packages are still referenced.
- A minimal registry server, or a choice to reuse an OCI registry as the backend.

# 5. Release

- Run vpokd with minimal privileges: socket permissions, and only the access to /dev/kvm it needs (the architecture asks for a small privileged surface).
- A README (it's currently one line), plus systemd units and an install script.
- Fill docs/decisions/ with records for the choices above: build isolation, base images, 9p vs virtio-fs, control protocol, registry format.
- CI that runs test_runner.sh.
