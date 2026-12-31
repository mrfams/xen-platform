// Shown while a screen loads its data. One short message, read out once, so
// the page does not jump when the content arrives.
export default function AppLoading() {
  return (
    <div className="pane-inner" aria-busy="true" role="status">
      <p className="muted">Loading…</p>
    </div>
  );
}
