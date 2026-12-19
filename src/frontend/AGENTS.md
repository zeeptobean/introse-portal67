## Primary Source of Truth: 
  - Inspect and follow `./src/frontend/llms/svelte-llms-small.md` for basic Svelte 5 reference
  - Inspect and follow other .md file in `./src/frontend/llms/*` for more concrete references
  - Always make careful confirmation to the human on architectural change
- **Code preference**
  - Strictly avoid nested ternary
  - Strictly adhere to Svelte 5 and newest version of SvelteKit. Do not use Svelte 4 
  - Use Tailwind CSS utility classes; avoid inline styles or custom ad-hoc CSS unless strictly necessary.
  - Use phosphor-svelte for icons
  - Use Bits UI 

## phosphor-svelte Preference
  - Naming Convention: Always import components using the Icon suffix (e.g., FolderIcon, BellIcon). Unprefixed names are deprecated in v3.
  - Catalog & Weights: Includes 1,512 icons across 6 weights (thin, light, regular, bold, fill, duotone). Browse exact icon names on Phosphor Icons.
  - Component Props: Every icon accepts color (CSS color string), size (number or string), weight (one of the 6 weights), and mirrored (boolean).
  Usage Example:
  ```svelte
  <script>
    import BellIcon from "phosphor-svelte/lib/BellIcon";
    import IconContext from "phosphor-svelte/lib/IconContext";
  </script>

  <IconContext values={{ size: 24, weight: "duotone", color: "currentColor" }}>
    <BellIcon />
  </IconContext>
  ```

  - Performance & Vite Optimization: 
    + Direct Imports: Import icons from `phosphor-svelte/lib/<Name>Icon` rather than barrel imports (import { ... } from "phosphor-svelte") to avoid slow dev-server compilation.
    + Vite Plugin: Add sveltePhosphorOptimize() from phosphor-svelte/vite to your Vite plugins array to automatically rewrite barrel imports into direct imports during builds.