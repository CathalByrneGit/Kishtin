import { expect, test } from "bun:test";
import { readAddress, writeAddress } from "./address";

const at = (pathname: string, search: string, hash: string) => ({ pathname, search, hash });

test("the app's page is the address's path", () => {
  expect(readAddress(at("/records", "?range=7", ""), false)).toEqual({ path: "/records", search: "?range=7" });
  expect(writeAddress("/records", "?range=7", false)).toBe("/records?range=7");
});

test("in the demo the page lives after the #", () => {
  expect(readAddress(at("/Kishtin/demo/", "", "#/records?range=7"), true)).toEqual({ path: "/records", search: "?range=7" });
  expect(readAddress(at("/Kishtin/demo/", "", ""), true)).toEqual({ path: "/", search: "" });
  expect(readAddress(at("/Kishtin/demo/", "", "#/pass"), true)).toEqual({ path: "/pass", search: "" });
  expect(writeAddress("/records", "?range=7", true)).toBe("#/records?range=7");
});

test("a # that is not a page is the first page", () => {
  expect(readAddress(at("/Kishtin/demo/", "", "#pair=abc"), true)).toEqual({ path: "/", search: "" });
});
