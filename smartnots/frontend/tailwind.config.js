/** @type {import('tailwindcss').Config} */
export default {
  content: ["./index.html", "./src/**/*.{js,jsx}"],
  theme: {
    extend: {
      colors: {
        ink: "#1a1a1a",
        paper: "#f7f6f3",
        accent: "#0e7490",
        mist: "#e6f1f3",
      },
    },
  },
  plugins: [],
};
