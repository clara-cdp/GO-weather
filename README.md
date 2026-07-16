# GO Weather

A desktop weather app built with Go and Fyne.

## Status

This project is still in progress. The app is not finished yet, but the repository is set up so development can continue later without losing the current build context.

## Tech Stack

- Go
- Fyne
- SQLite
- Docker

## Project Structure

- `main.go`: app entry point
- `repository/`: SQLite repository and migration logic
- `bundled.go`: bundled image resources used by the UI
- `Dockerfile`: container build definition
- `DOCUMENTATION.md`: project notes and current Docker verification details

## Docker

The project has been dockerized and the image build was verified on July 16, 2026.

Build the image from PowerShell:

```powershell
docker build -t go-weather .
```

Note:

- This is a desktop GUI app, not a web server.
- The Docker image build is verified.
- Running the GUI from Docker on Windows will need extra display setup later.

## Local Development

Requirements:

- Go
- A working desktop environment for Fyne

Run locally:

```powershell
go run .
```

## Notes

- The app uses SQLite for local data storage.
- Some project notes and verification details were moved to `DOCUMENTATION.md` to keep this README focused on the repository itself.
