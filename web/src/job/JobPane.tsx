/** The right-hand pane of Downloads: one job in the v2 template. Stub until the pane is built. */
export function JobPane({
  id,
  onClose,
}: {
  id: string;
  onClose: () => void;
}) {
  return (
    <div>
      {id}
      <button onClick={onClose}>x</button>
    </div>
  );
}
