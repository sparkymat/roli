import React, { StrictMode } from "react";
import dayjs from "dayjs";
import relativeTime from "dayjs/plugin/relativeTime"; // import plugin
import utc from "dayjs/plugin/utc"; // import plugin
import { createRoot } from "react-dom/client";
import { Provider } from "react-redux";
import { HashRouter } from "react-router-dom";
import { Button, MantineProvider, Text } from "@mantine/core";
import { ContextModalProps, ModalsProvider } from "@mantine/modals";
import { Notifications } from "@mantine/notifications";

import { store } from "./store";
import { App } from "./components/App";

import "./style.css";

// eslint-disable-next-line import/extensions, import/no-unresolved
import "@mantine/core/styles.css";
// eslint-disable-next-line import/extensions, import/no-unresolved
import "@mantine/dates/styles.css";
// eslint-disable-next-line import/extensions, import/no-unresolved
import "@mantine/carousel/styles.css";
import { theme } from "./theme";

dayjs.extend(relativeTime); // use plugin
dayjs.extend(utc);

const ErrorModal = ({
  context,
  id,
  innerProps,
}: ContextModalProps<{ modalBody: string }>) => (
  <>
    <Text size="sm">{innerProps.modalBody}</Text>
    <Button fullWidth mt="md" onClick={() => context.closeModal(id)}>
      Ok
    </Button>
  </>
);

const StyledApp = () => (
  <MantineProvider defaultColorScheme="auto" theme={theme}>
    <ModalsProvider modals={{ error: ErrorModal }}>
      <Notifications position="bottom-right" />
      <StrictMode>
        <App />
      </StrictMode>
    </ModalsProvider>
  </MantineProvider>
);

const element = document.getElementById("roli-app");

if (element) {
  const root = createRoot(element);
  root.render(
    <Provider store={store}>
      <HashRouter>
        <StyledApp />
      </HashRouter>
    </Provider>
  );
}
