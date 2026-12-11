# Lumna Frontend

Angular 22 single-page application for Lumna, embedded into the Go binary at build time.

## Tech Stack

- **Framework:** Angular 22 (standalone components)
- **State management:** NgRx (`@ngrx/store`, `@ngrx/effects`, `@ngrx/entity`, `@ngrx/signals`)
- **UI & Styling:** Angular Material + custom token-based SCSS (`src/styles/`)
- **Rich Text:** `ngx-editor`
- **Testing & Linting:** Vitest, ESLint (`angular-eslint`), Prettier

## Project Structure

Organized following a Feature-Sliced Design (FSD) layout under `src/app/`:

```text
src/app/
├── core/       # App-wide services, auth interceptors, WebSocket client, global store
├── entities/   # Domain models, DTOs, entity state & selectors
├── features/   # User interactions (task edit, drag-and-drop, assignments, filters)
├── widgets/    # Composed UI blocks (kanban board, navigation, modals, activity feed)
├── pages/      # Routed page views
└── shared/     # Reusable UI primitives, pipes, directives, utilities
```

## Commands

Run from `frontend/` (or with `yarn --cwd=./frontend <script>` from the repo root):

```bash
yarn install      # Install dependencies
yarn start        # Start dev server at http://localhost:4200 (proxied via proxy.conf.json)
yarn build        # Production build into ../resources/frontend_build/dist
yarn watch        # Development build in watch mode
yarn test         # Run unit tests with Vitest
yarn lint         # Run ESLint across src/
yarn lint:fix     # Auto-fix ESLint issues
```

> **Note:** `yarn build` outputs directly into `../resources/frontend_build/dist`, which is
> embedded into the Go binary when running `make build` from the repository root.
