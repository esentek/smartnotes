/** @type {import('tailwindcss').Config} */
export default {
  content: ["./index.html", "./src/**/*.{js,jsx}"],
  theme: {
    extend: {
      colors: {
        ink: "#1a1a1a",
        paper: "#f7f6f3",
        accent: "#3f5b74",
        mist: "#eef1f4",
      },
    },
  },
  plugins: [],
};
