/*
 ** TailwindCSS Configuration File
 **
 ** Docs: https://tailwindcss.com/docs/configuration
 ** Default: https://github.com/tailwindcss/tailwindcss/blob/master/stubs/defaultConfig.stub.js
 */
// Tailwind 1 values, which the design was built on. Tailwind 3 ties a line height
// to every font size and has more spacing steps.
const spacing = {
  px: "1px",
  0: "0",
  1: "0.25rem",
  2: "0.5rem",
  3: "0.75rem",
  4: "1rem",
  5: "1.25rem",
  6: "1.5rem",
  8: "2rem",
  10: "2.5rem",
  12: "3rem",
  16: "4rem",
  20: "5rem",
  24: "6rem",
  32: "8rem",
  40: "10rem",
  48: "12rem",
  56: "14rem",
  64: "16rem"
};
const fontSize = {
  xxxs: "0.25rem",
  xxs: "0.5rem",
  xs: "0.75rem",
  sm: "0.875rem",
  base: "1rem",
  lg: "1.125rem",
  xl: "1.25rem",
  "2xl": "1.5rem",
  "3xl": "1.875rem",
  "4xl": "2.25rem",
  "5xl": "3rem",
  "6xl": "4rem"
};

export default {
  content: [
    "./components/**/*.vue",
    "./layouts/**/*.vue",
    "./pages/**/*.vue"
  ],
  theme: {
    spacing,
    fontSize,
    colors: {
      white: "#FFFFFF",
      black: "#000000",
      cyan: "#66FFFF",
      redPink: "#FE98CD",
      green: "#66FFB2",
      lightBlue: "#A3CDFF",
      lightPink: "#F199FF",
      yellow: "#FFEE52",
      lightOrange: "#FFC89F",
      aquaGreen: "#7BFFC8",
      brightPink: "#FFA4F6",
      lime: "#D4FF00",
      red: "#FF4646",
      lightGreen: "#B5FFD8",
      transparent: "transparent"
    },
    extend: {
      spacing: {
        '72': '18rem',
        '84': '21rem',
        '96': '24rem',
        '108': '27rem',
        '120': '30rem',
        '128': '33rem',
        '144': '39rem',
      },
      opacity: {
        '5': '.05',
        '8': '.08',
        '10': '.1',
        '15': '.15'
      },
      padding: {
        '0_5': '0.125rem',
        '1_5': '0.375rem'
      },
      borderRadius: {
        'xl': "1rem"
      },
      borderWidth: {
        '2': '2px',
        '3': '3px',
        '4': '4px'
      }
    }
  },
  plugins: []
};
