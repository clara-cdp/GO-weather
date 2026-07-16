# GO---weather

A weather app created in Go with Fyne.

## Docker

This Docker setup is intentionally positioned as build-first, so you can come back later after updating Go on your computer.

The app itself is still unfinished, and because it is a desktop GUI app, actually running the windowed app from Docker will need extra display setup later. For now, the useful part is having a containerized Linux build environment saved in the repo.

### What this gives you now

- A Docker build definition for the project.
- A repeatable Linux-based build environment.
- A good starting point to revisit once the app and local Go setup are ready.

### Build the image

From the project folder in PowerShell:

```powershell
docker build -t go-weather .
```

### Current status

Verified on July 16, 2026:

- Docker is installed and available on this machine.
- The repo now includes a Dockerfile and docker ignore file.
- Two cross-platform build blockers were removed from the source:
  - an empty `tab-records.go` file that broke Go parsing
  - a Windows-only import in `ui.go` that broke Linux builds
- The Dockerfile includes the Linux development libraries Fyne needs during build.
- A full Docker image build completed successfully.

### Important note

This should be treated as a verified build checkpoint, not a fully verified release container.

What is confirmed:

- the project builds into a Linux Docker image successfully
- the repo is in a good state to return to later

What is not yet confirmed:

- the unfinished app behavior itself
- GUI window launching from Docker on Windows
- full runtime behavior inside the container
