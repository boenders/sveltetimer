# Svelte Timer
#### Sleek and simple time-tracking

This is a personal project to explore new technologies.
It is a reimplementation of an older personal project to replace CloudKit dependence and provide access from multiple platforms
- Old project: [Worktimer](https://github.com/boenders/worktimer)

## Features

Planned feature set to reach equilibrium with the initial project: 

- Tracking of time as closed units.
- Automatic calculation of intermittent break times.
- Ability to categorize work times into projects.
- Possibility to do light analysis on the work done for each project (days, hours, typical weekdays).

Project progression:
| System                    | State                       |
| ------------------------- | --------------------------- |
| Backend                   | in progress :orange_circle: |
| Web                       | in progress :orange_circle: |
| iOS native                | not started :white_circle:  |
| watchOS native            | not started :white_circle:  |
| iOS system features       | not started :white_circle:  |
| watchOS system features   | not started :white_circle:  |
| Android native            | not started :white_circle:  |



## Technologies used

#### Backend:
- Written in Golang
- Fiber web framework for the REST-API.
- Ent ORM for database connection.
- Clerk as the authorization provider.

#### Web-frontend:
- Written in Typescript.
- Svelte and SvelteKit based.
- Styled using Tailwindcss 4.
- Localized using inlang.

#### iOS & watchOS native frontends:
- Planned to be written in Swift + SwiftUI.

#### iOS & watchOS system features:
- Interactive widgets on both platforms.
- Live activities while working.
- Support for shortcuts and Siri.

#### Android frontend:
- Additional research required, likely Kotlin based.

## Getting Started:

#### Backend:
- The backend service requires a working clerk setup with password based authentication, to prepare this some knowledge
  of the clerk service is required.
- To start the application, the following environment variables need to be put in an .env file at the project root:
    APP_ENVIRONMENT=development
    POSTGRES_DSN
    POSTGRES_USER
    POSTGRES_PASSWORD
    POSTGRES_DB
    CLERK_KEY
    WEBHOOK_Key
- The backend needs to be able to receive "user_event" webhooks from clerk when a user was created, for example through [ngrok](https://ngrok.com/)
- The backend is then started using `docker compose up`, no local golang installation etc. required.


#### Frontend:
- The following environment variables are required to have the frontend working:
VITE_CLERK_PUBLISHABLE_KEY
VITE_API_URL

- Before starting it, install all required packages preferrably using `pnpm install`.
- After package installation run `pnpm run dev` to start the SvelteKit server.
- The webpage should be accessible at `http://localhost:5173`.

## Demo Screenshots

#### Landing Page:
<img width="1476" height="1387" alt="LandingPage" src="https://github.com/user-attachments/assets/ceda0aa2-4c2b-4a98-8e82-6cf4f8e80289" />


#### Main Dashoboard:
<img width="1476" height="1387" alt="MainDashboard" src="https://github.com/user-attachments/assets/be2833d7-2b7a-45fb-bc29-d282ec68ab6c" />

