import { describe, it, expect, vi } from "vitest";
import PdfViewer from "@/views/files/PdfViewer.vue";
import source from "@/views/files/PdfViewer.vue?raw";

// What this is protecting.
//
// The pdfjs document was originally returned from data(), which made Vue wrap it in a
// reactive Proxy. The render loop then compared the stored document against the one it was
// rendering, to stop an older render continuing after a newer one had started. A proxy is
// never identical to the object it wraps, so that check fired on the first page of every
// render: the viewer produced no pages, threw no exception, showed no error, and left a
// blank screen. It took three deploys to find, because nothing failed loudly at any point.
//
// This cannot be caught by a build, and mounting the component would need a real canvas and
// a real PDF. What can be asserted cheaply is the shape of the mistake: heavy library
// objects must not live in reactive state, and identity checks must not be made against
// things Vue may have wrapped.

describe("PdfViewer", () => {
  it("keeps the pdfjs document out of reactive state", () => {
    const initial = PdfViewer.data();
    expect(Object.keys(initial)).not.toContain("doc");
  });

  it("only holds render status in data, nothing Vue would deep-proxy", () => {
    // Anything added here later gets wrapped in a Proxy. Strings and booleans are fine;
    // a document, a worker or a canvas is not.
    const initial = PdfViewer.data();
    for (const value of Object.values(initial)) {
      expect(["string", "boolean", "number"]).toContain(typeof value);
    }
  });
});

describe("nextRenderSeq", () => {
  // Vue sets up immediate watchers before the created hook, so the first call happens with
  // renderSeq still undefined. ++undefined is NaN, and NaN !== NaN, so the render guard
  // rejected its own render on page one and drew nothing at all.
  it("starts at 1 even when nothing has initialised it", () => {
    const ctx = {};
    expect(PdfViewer.methods.nextRenderSeq.call(ctx)).toBe(1);
    expect(Number.isNaN(ctx.renderSeq)).toBe(false);
  });

  it("increases, so an older render can tell it has been superseded", () => {
    const ctx = {};
    const first = PdfViewer.methods.nextRenderSeq.call(ctx);
    const second = PdfViewer.methods.nextRenderSeq.call(ctx);
    expect(second).toBe(first + 1);
    expect(first).not.toBe(ctx.renderSeq);
  });

  it("returns a value that compares equal to itself", () => {
    // The whole point: whatever this returns must satisfy `seq === this.renderSeq` for the
    // current render. NaN does not, which is how a blank viewer happened twice.
    const ctx = {};
    const seq = PdfViewer.methods.nextRenderSeq.call(ctx);
    expect(seq === ctx.renderSeq).toBe(true);
  });
});

describe("the pinned pdfjs version", () => {
  // pdfjs 6.2.108 was installed first and could never have worked. Its modern build calls
  // Map.prototype.getOrInsertComputed, a proposal-stage method absent from shipping
  // browsers -- Chromium 141 does not have it -- so every render threw an internal error
  // regardless of the arguments passed. Proven with the real library in real Chromium, not
  // inferred.
  //
  // The 6.x line is used through its legacy build, which polyfills those methods. pdfjs 6
  // also removed PDFDocumentProxy.destroy() and decodes JBIG2, CCITT and JPEG 2000 images
  // with files it loads from `wasmUrl`. Version, build and call signature have to move
  // together. A careless major bump breaks rendering silently, which is exactly how this
  // feature burned five deploys, so the pin is asserted here rather than trusted to a comment.
  it("stays on the 6.x line", async () => {
    const pkg = await import("../../../package.json");
    const range = (pkg.default || pkg).dependencies["pdfjs-dist"];
    expect(range).toMatch(/^\^?6\./);
  });

  it("uses the legacy build, the decoder files and the loading task's destroy", () => {
    expect(source).toContain('import("pdfjs-dist/legacy/build/pdf.mjs")');
    expect(source).toContain('"pdfjs-dist/legacy/build/pdf.worker.min.mjs"');
    expect(source).toContain("wasmUrl:");
    expect(source).toContain("this.loadingTask.destroy()");
    expect(source).not.toMatch(/this\.doc\.destroy\(/);
  });

  it("destroys the loading task, then lets it go", () => {
    const destroy = vi.fn();
    const ctx = { loadingTask: { destroy } };
    PdfViewer.methods.destroyDoc.call(ctx);
    expect(destroy).toHaveBeenCalledOnce();
    expect(ctx.loadingTask).toBeNull();
  });
});

describe("component lifecycle", () => {
  // There was a created() hook here that initialised renderSeq to 0. Vue sets up immediate
  // watchers before created() runs, so load() had already incremented the counter to 1 by
  // the time the hook reset it, and the render guard then compared 1 against 0 and stopped
  // on the first page. No error, no message, a blank viewer -- and it survived two attempts
  // at fixing the counter itself, because the counter was never the problem.
  //
  // Both fields are initialised at their point of use now. This asserts the hook has not
  // come back, since anything it initialises races the watcher that has already run.
  it("has no created hook to race the immediate watcher", () => {
    expect(PdfViewer.created).toBeUndefined();
  });
});
