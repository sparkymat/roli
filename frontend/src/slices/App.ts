import { createSlice } from "@reduxjs/toolkit";

export interface State {
  loading: boolean;
  errorMessage: string;
  showError: boolean;
}

const initialState: State = {
  loading: false,
  errorMessage: "",
  showError: false,
};

const slice = createSlice({
  name: "app",
  initialState,
  reducers: {},
});

// eslint-disable-next-line no-empty-pattern
export const {} = slice.actions;

export const { reducer } = slice;
