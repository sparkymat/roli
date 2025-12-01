// theme.ts
import { createTheme, mergeMantineTheme, DEFAULT_THEME } from "@mantine/core";

import "./style.css";

const themeOverride = createTheme({
  defaultRadius: "none",
  primaryColor: "blue",
  primaryShade: 9,
  components: {},
  fontFamily: "PT Sans, sans-serif",
  headings: { fontFamily: "Montserrat, sans-serif" },
});

// eslint-disable-next-line import/prefer-default-export
export const theme = mergeMantineTheme(DEFAULT_THEME, themeOverride);
