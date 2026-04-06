# Frontend Skills (Vite + React + TypeScript)

## Stack
- **Framework:** React 19 with TypeScript
- **Build Tool:** Vite
- **Language:** TypeScript (strict mode)

## Conventions
- Components in `src/components/` — one component per file, PascalCase naming
- Pages/routes in `src/pages/` if using a router
- Shared types in `src/types/`
- API calls in `src/api/` — centralized fetch wrappers
- Use functional components with hooks, no class components

## API Integration
- Backend runs at `http://localhost:8080`
- Use `fetch` or a thin wrapper for API calls
- Define response types for all API endpoints
- Handle loading, error, and success states

## Styling
- CSS Modules (`.module.css`) for component-scoped styles
- Global styles in `src/index.css`

## Testing
- Use Vitest for unit tests
- React Testing Library for component tests
- Test files alongside source: `Component.test.tsx`

## Build & Dev
- `npm run dev` — dev server on port 5173
- `npm run build` — production build to `dist/`
- `npm run preview` — preview production build locally
