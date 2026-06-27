import type { Config } from "tailwindcss";

const config: Config = {
  content: ["./app/**/*.{ts,tsx}", "./components/**/*.{ts,tsx}", "./lib/**/*.{ts,tsx}"],
  theme: {
    extend: {
      colors: {
        border: "hsl(214 24% 88%)",
        muted: "hsl(210 20% 96%)",
        ink: "hsl(220 29% 13%)",
        brand: "hsl(173 74% 31%)",
        accent: "hsl(25 95% 53%)"
      }
    }
  },
  plugins: []
};

export default config;
