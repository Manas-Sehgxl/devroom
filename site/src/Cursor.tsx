export const Cursor = ({ who, name }: { who: string; name: string }) => (
  <span className={`cursor ${who}`}>
    <svg viewBox="0 0 24 26" aria-hidden="true">
      <path d="M2 2l19 9.5-8.4 2.6L9 23z" />
    </svg>
    <b>{name}</b>
  </span>
);
