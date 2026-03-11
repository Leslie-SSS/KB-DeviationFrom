import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { beforeEach, describe, expect, it } from "vitest";
import { LanguageSwitcher } from "../LanguageSwitcher";
import i18n, { syncDocumentLanguage } from "../../i18n";

describe("LanguageSwitcher", () => {
  beforeEach(async () => {
    localStorage.clear();
    await i18n.changeLanguage("en");
    syncDocumentLanguage("en");
  });

  it("toggles language and syncs document metadata", async () => {
    render(<LanguageSwitcher />);

    expect(
      screen.getByRole("button", { name: "Switch language" }),
    ).toHaveTextContent("中文");
    expect(document.documentElement.lang).toBe("en");

    fireEvent.click(screen.getByRole("button", { name: "Switch language" }));

    await waitFor(() => {
      expect(document.documentElement.lang).toBe("zh-CN");
      expect(document.title).toBe("KbDeviationFrom - 全市场极值背离监控");
      expect(
        screen.getByRole("button", { name: "切换语言" }),
      ).toHaveTextContent("EN");
    });
  });
});
