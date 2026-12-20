import {
  Activity,
  ArrowDown,
  ArrowUp,
  ArrowUpRight,
  Bell,
  Box,
  ChartColumn,
  Check,
  ChevronDown,
  ChevronLeft,
  ChevronRight,
  ChevronsUpDown,
  CircleMinus,
  CircleSlash,
  CircleUser,
  CircleX,
  Clock3,
  Copy,
  Cpu,
  Database,
  ExternalLink,
  Eye,
  EyeOff,
  FileText,
  FlaskConical,
  FolderPlus,
  Funnel,
  Globe,
  HardDrive,
  History,
  Info,
  KeyRound,
  LayoutGrid,
  Library,
  Link2,
  LoaderCircle,
  LogOut,
  type LucideIcon,
  Mail,
  Menu,
  MessagesSquare,
  Minus,
  Monitor,
  Moon,
  Pause,
  Pencil,
  Play,
  Plug,
  Plus,
  RotateCw,
  ScrollText,
  Search,
  Send,
  ServerCog,
  Settings,
  Shield,
  Sparkles,
  Sun,
  Trash2,
  TriangleAlert,
  Upload,
  Users,
  Webhook,
  Wrench,
  X
} from "lucide-react";

const ICONS = {
  overview: LayoutGrid,
  collections: Library,
  chat: MessagesSquare,
  evaluations: FlaskConical,
  models: Cpu,
  connectors: Plug,
  webhooks: Webhook,
  api_keys: KeyRound,
  mcp: ServerCog,
  usage: ChartColumn,
  access_log: ScrollText,
  audit: History,
  users: Users,
  settings: Settings,
  document: FileText,
  security: Shield,
  suggest: Sparkles,
  send: Send,
  retry: RotateCw,
  mail: Mail,
  bell: Bell,
  box: Box,
  activity: Activity,
  user: CircleUser,
  search: Search,
  filter: Funnel,
  plus: Plus,
  menu: Menu,
  chevron: ChevronDown,
  switch: ChevronsUpDown,
  previous: ChevronLeft,
  next: ChevronRight,
  sign_out: LogOut,
  spinner: LoaderCircle,
  copy: Copy,
  copied: Check,
  close: X,
  info: Info,
  warn: TriangleAlert,
  bad: CircleX,
  system: Monitor,
  light: Sun,
  dark: Moon,
  disk: HardDrive,
  download: ArrowDown,
  upload: Upload,
  up: ArrowUp,
  logs: ScrollText,
  unknown: Minus,
  processing: ArrowUpRight,
  queued: Clock3,
  cancelled: CircleSlash,
  empty: FolderPlus,
  play: Play,
  pause: Pause,
  link: Link2,
  build: Wrench,
  globe: Globe,
  database: Database,
  chart: ChartColumn,
  trash: Trash2,
  check: Check,
  off: CircleMinus,
  show: Eye,
  hide: EyeOff,
  external: ExternalLink,
  pencil: Pencil
} satisfies Record<string, LucideIcon>;

export type IconName = keyof typeof ICONS | "logo";

export const Icon = ({
  name,
  className,
  size = 16
}: {
  name: IconName;
  className?: string;
  size?: number;
}) => {
  if (name === "logo") return <Logo className={className} size={size} />;
  const Glyph = ICONS[name];
  return (
    <Glyph
      className={className}
      width={size}
      height={size}
      strokeWidth={1.75}
      aria-hidden="true"
    />
  );
};

const Logo = ({ className, size }: { className?: string; size: number }) => {
  return (
    <svg
      className={className}
      viewBox="0 0 24 24"
      width={size}
      height={size}
      fill="none"
      stroke="currentColor"
      strokeWidth={1.75}
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <rect x="3.5" y="3.5" width="17" height="3.5" rx="1.75" />
      <rect x="3.5" y="10.25" width="12.5" height="3.5" rx="1.75" />
      <rect x="3.5" y="17" width="8" height="3.5" rx="1.75" />
    </svg>
  );
};
