import { flushPromises, mount } from "@vue/test-utils";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import NumberTicker from "../../src/components/UI/NumberTicker.vue";

describe("NumberTicker", () => {
  beforeEach(() => {
    vi.stubGlobal(
      "matchMedia",
      vi.fn().mockReturnValue({ matches: true, addEventListener: vi.fn(), removeEventListener: vi.fn() }),
    );
    vi.stubGlobal(
      "IntersectionObserver",
      class {
        callback: IntersectionObserverCallback;
        constructor(callback: IntersectionObserverCallback) {
          this.callback = callback;
        }
        observe() {
          this.callback(
            [{ isIntersecting: true } as IntersectionObserverEntry],
            this as unknown as IntersectionObserver,
          );
        }
        disconnect() {}
        unobserve() {}
        takeRecords() {
          return [];
        }
      },
    );
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("formata em BRL e respeita prefers-reduced-motion", async () => {
    const wrapper = mount(NumberTicker, {
      props: { value: 1234.5 },
    });
    await flushPromises();
    await new Promise((resolve) => setTimeout(resolve, 0));
    await wrapper.vm.$nextTick();
    expect(wrapper.text()).toContain("1.234,50");
    expect(wrapper.get(".number-ticker").classes()).toContain("number-ticker");
  });

  it("reanima quando o valor muda", async () => {
    const wrapper = mount(NumberTicker, {
      props: { value: 10 },
    });
    await flushPromises();
    await new Promise((resolve) => setTimeout(resolve, 0));
    await wrapper.setProps({ value: 20 });
    await wrapper.vm.$nextTick();
    expect(wrapper.text()).toContain("20,00");
  });
});
