# Svelte Timer
#### Sleek and simple time tracking

This is a personal project to explore new technologies.
It is a reimplementation of an older personal project to replace the CloudKit dependency and provide access from multiple platforms.
- Old project: [Worktimer](https://github.com/boenders/worktimer)

## Features

Planned feature set to reach parity with the initial project: 

- Tracking time as closed units.
- Automatic calculation of intermittent break times.
- Ability to categorize work times into projects.
- Light analysis of the work done for each project (days, hours, typical weekdays).

Project progression:
| System                    | State                       |
| ------------------------- | --------------------------- |
| Backend                   | In Progress :orange_circle: |
| Web                       | In Progress :orange_circle: |
| iOS native                | Not Started :white_circle:  |
| watchOS native            | Not Started :white_circle:  |
| iOS system features       | Not Started :white_circle:  |
| watchOS system features   | Not Started :white_circle:  |
| Android native            | Not Started :white_circle:  |



## Technologies used

#### Backend:
- Written in Go.
- Fiber web framework for the REST API.
- Uses the Ent ORM for database access.
- Clerk as the authentication/authorization provider.

#### Web-frontend:
- Written in TypeScript.
- Based on Svelte and SvelteKit based.
- Styled using Tailwind CSS 4.
- Localized using Inlang.

#### iOS & watchOS native frontends:
- Planned to be written in Swift and SwiftUI.

#### iOS & watchOS system features:
- Interactive widgets on both platforms.
- Live Activities while working.
- Support for Shortcuts and Siri.

#### Android frontend:
- Additional research required; likely Kotlin-based.

## Getting started:

#### Backend:
- The backend service requires a working Clerk setup with password-based authentication, to set this up, some knowledge
  of the Clerk service is required.
- To start the application, the following environment variables need to be put in an .env file at the project root:
```
APP_ENVIRONMENT=development
POSTGRES_DSN
POSTGRES_USER
POSTGRES_PASSWORD
POSTGRES_DB
CLERK_KEY
WEBHOOK_KEY
```
- The backend needs to be able to receive "user.created" webhooks from Clerk when a user was created, for example via [ngrok](https://ngrok.com/)
- The backend is then started using `docker compose up`, no local Go installation etc. required.


#### Frontend:
- The following environment variables are required to have the frontend working:
```
VITE_CLERK_PUBLISHABLE_KEY
VITE_API_URL
```

- Before starting it, install all required packages preferably using `pnpm install`.
- After package installation run `pnpm run dev` to start the SvelteKit server.
- The webpage should be accessible at `http://localhost:5173`.

## Demo Screenshots

#### Landing page:
<img width="1476" height="1387" alt="LandingPage" src="https://github.com/user-attachments/assets/ceda0aa2-4c2b-4a98-8e82-6cf4f8e80289" />


#### Main dashboard:
<img width="1476" height="1387" alt="MainDashboard" src="https://github.com/user-attachments/assets/be2833d7-2b7a-45fb-bc29-d282ec68ab6c" />

