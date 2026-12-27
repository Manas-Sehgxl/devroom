// These types follow internal/protocol/messages.go and the state in internal/helper/window.go.
export type Role = "view" | "comment" | "edit" | "host";
export type Person = { id: string; name: string; lang: string; role: Role; color: string };
export type Agent = { id: string; owner: string; kind: string; name: string; state: string; file?: string; thread?: string };
export type Target = { page: string; selector: string; tag?: string; elId?: string; testId?: string; text?: string; near?: string; source?: string; x: number; y: number };
export type Note = { id: string; by: string; name: string; color: string; lang: string; agent?: boolean; text: string; at: number };
export type Task = {
  kind: "task" | "question" | "chat";
  text: string;
  sarvam: boolean;
  state: "reading" | "waiting" | "working" | "done" | "failed" | "dismissed";
  agent?: string;
  agentKind?: string;
  owner?: string;
  file?: string;
  result?: string;
};
export type Thread = { id: string; target?: Target; notes: Note[]; resolved?: boolean; task?: Task; at: number };
export type RoomEntry = { name: string; dir?: string; url?: string; people: number; agents: number; working: number; waiting: number; host: boolean; open: boolean; here: boolean };

export type HomeState = { home: true; rooms: RoomEntry[]; key: boolean; version: string; dir: string; sep: string };
export type Dirs = { path: string; parent: string; project: string; items: { name: string; path: string; project: string }[] };
export type State = {
  home?: false;
  version: string;
  room: string;
  me: Person;
  people: Person[] | null;
  agents: Agent[] | null;
  threads: Thread[] | null;
  tr: Record<string, string>;
  online: boolean;
  problem: string;
  ended: string;
  host: boolean;
  sarvam: boolean;
  myAgents: { kind: string; name: string }[];
  undo: Record<string, boolean>;
  code: Code | null;
  asking: Record<string, boolean>;
  news: number;
  summary: string;
  speak: boolean;
  model: string;
  models: string[] | null;
  app: { url: string; ready: boolean; script: string; project: boolean; empty: boolean; dir: string };
  languages: Record<string, string>;
  rooms: RoomEntry[];
  invite?: string;
  tunnel?: "" | "none" | "starting" | "on";
  password?: boolean;
  joinRole?: Role;
};

export type Hunk = { line: number; mine: string[]; theirs: string[] };
export type FileItem = { path: string; state: "conflict" | "differs" | "approve" | "held"; from?: string; hunks?: Hunk[]; gone?: "mine" | "theirs"; seen: string };
export type Code = { on: boolean; paused?: string; waiting: number; files: number; items: FileItem[]; last: { path: string; by: string; at: number }[] | null; problems?: string[] };
export type Versions = { path: string; state: FileItem["state"]; mine: string | null; theirs: string | null; from: string; draft: string; hunks: Hunk[] | null; seen: string };
export type Saved = { id: string; path: string; why: string; at: number; new: boolean };

// Messages between the window and the layer in the app.
export type Cursor = { id: string; name: string; color: string; target: Target; text?: string; status?: string; box?: boolean };
export type Pin = { id: string; color: string; label: string; target: Target; active: boolean };
export type Scene = { cursors: Cursor[]; pins: Pin[]; picking: boolean; focus?: string };
export type FromProbe =
  | { type: "hello" | "page"; page: string }
  | { type: "move"; target: Target | null }
  | { type: "picked"; target: Target }
  | { type: "pin"; id: string }
  | { type: "missing"; ids: string[] }
  | { type: "outline"; targets: Target[] }
  | { type: "key"; key: string };
