import { AboutService, type About } from "../../bindings/github.com/JasonPKnoll/utanabi/internal/app";
import { toAppError, type AppError } from "./errors";
import { placeholderAbout } from "./placeholders";

// The About screen's state, shared by its phone and desktop layouts (screens/phone/About.svelte and
// screens/desktop/About.svelte): the app's version and the full credits its data asks for. While it loads, shown is
// stand-in credits, so the layouts draw a skeleton in their own shape.
export class AboutScreen {
  about = $state<About | null>(null);
  failure = $state<AppError | null>(null);
  loading = $derived(this.about === null);
  shown = $derived(this.about ?? placeholderAbout);

  constructor(info: () => Promise<About> = AboutService.Info) {
    info()
      .then((about) => (this.about = about))
      .catch((err: unknown) => (this.failure = toAppError(err)));
  }
}
