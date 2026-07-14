/** @type {import('tailwindcss').Config} */
module.exports = {
  content: [
    "./internal/http/templates/**/*.html",
    "./internal/http/handlers/**/*.go",
  ],
  theme: {
    extend: {
      colors: {
        brand: {
          DEFAULT: "#c75b39",
          soft: "#e2703a",
          warm: "#d9a03f",
          green: "#4f9153",
          plum: "#8a6fb3",
        },
        bg: "#fdf8ee",
        card: "#fffdf7",
        ink: "#2b2822",
        muted: "#6b6558",
        line: "#e6dfcf",
      },
      fontFamily: {
        sans: ["Nunito", "system-ui", "sans-serif"],
      },
      boxShadow: {
        card: "0 1px 2px rgba(0,0,0,0.04), 0 4px 12px rgba(60,40,10,0.05)",
      },
    },
  },
  plugins: [],
};
