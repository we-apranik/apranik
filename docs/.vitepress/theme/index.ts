import DefaultTheme from "vitepress/theme";
import { nextTick, onMounted, watch } from "vue";
import { useRoute } from "vitepress";
import type { Theme } from "vitepress";
import mediumZoom from "medium-zoom";
import { enhanceAppWithTabs } from "vitepress-plugin-tabs/client";
import "virtual:group-icons.css";
import "@fontsource-variable/jetbrains-mono";
import "@fontsource-variable/space-grotesk";
import "@fontsource-variable/instrument-sans";
import HomePage from "./HomePage.vue";
import ContributeDoors from "./ContributeDoors.vue";
import "./style.css";

// On a phone a diagram fits the page; a tap opens it at a readable size, to
// pan with a finger and pinch to zoom.
function openDiagramViewer(image: HTMLImageElement) {
  const viewer = document.createElement("div");
  viewer.className = "diagram-viewer";
  const close = document.createElement("button");
  close.type = "button";
  close.className = "diagram-viewer-close";
  close.setAttribute("aria-label", "Close diagram");
  close.textContent = "×";
  const large = document.createElement("img");
  large.src = image.currentSrc || image.src;
  large.alt = image.alt;
  viewer.append(large, close);
  const dismiss = () => {
    viewer.remove();
    document.documentElement.classList.remove("diagram-viewer-open");
  };
  close.addEventListener("click", dismiss);
  document.documentElement.classList.add("diagram-viewer-open");
  document.body.append(viewer);
}

export default {
  extends: DefaultTheme,
  // A diagram is a link to its own file; zooming replaces following it.
  setup() {
    const route = useRoute();
    const zoomDiagrams = () => {
      document.querySelectorAll(".vp-doc a > img").forEach((image) => {
        image.parentElement?.addEventListener("click", (event) => event.preventDefault(), true);
      });
      if (window.matchMedia("(min-width: 769px)").matches) {
        mediumZoom(".vp-doc img", { background: "var(--vp-c-bg)" });
      } else {
        document.querySelectorAll<HTMLImageElement>(".vp-doc a > img").forEach((image) => {
          image.addEventListener("click", () => openDiagramViewer(image));
        });
      }
    };
    onMounted(zoomDiagrams);
    watch(() => route.path, () => nextTick(zoomDiagrams));
  },
  enhanceApp({ app }) {
    enhanceAppWithTabs(app);
    app.component("HomePage", HomePage);
    app.component("ContributeDoors", ContributeDoors);
  },
} satisfies Theme;
