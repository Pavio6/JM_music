import { useState, useEffect, type ReactNode } from "react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { AudioLines, Languages, LogOut, Moon, Sun } from "lucide-react";
import { api, unwrap, setSession, type Session } from "../api-client";
import { initReactI18next, useTranslation } from "react-i18next";
import i18n from "i18next";
import "./theme.css";

const cache = new QueryClient({
  defaultOptions: { queries: { retry: 1, staleTime: 30000 } },
});
void i18n.use(initReactI18next).init({
  lng: localStorage.language || "en",
  fallbackLng: "en",
  resources: {
    en: {
      translation: {
        hideVideo: "Hide video",
        showVideo: "Show video",
        moveTrack: "Move draft to album",
        renameListener: "Edit public alias",
        renameArtist: "Rename artist",
        renameAlbum: "Rename album",
        removeCategory: "Remove category",
        removeTerm: "Remove filter",
        removePlacement: "Remove placement",
        addTag: "Add tag",
        addGenre: "Add genre",
        addRegion: "Add region",
        blockTerm: "Block phrase",
        retire: "Move to trash",
        recover: "Restore draft",
      },
    },
    zh: {
      translation: {
        "Sign in": "登录",
        Register: "注册",
        "Verification code": "验证码",
        "New code": "换一张",
        "Registration failed. Check the fields and code.":
          "注册失败，请核对输入及验证码。",
        "Use 3–32 letters, digits or underscores and a password of at least 12 characters (max 72 bytes).":
          "账号限 3–32 位英文字母、数字或下划线，密码至少 12 个字符且不超过 72 字节。",
        Avatar: "头像",
        "Current password": "当前密码",
        "New password": "新密码",
        "Change password": "修改密码",
        Account: "账号",
        Password: "密码",
        "Sign in to listen": "登录，开始聆听",
        "Welcome to Studio": "登录音乐工作台",
        "Could not sign in. Check the account and try again.":
          "登录失败，请核对账号后重试。",
        Discover: "发现",
        Queue: "播放队列",
        Library: "音乐库",
        Community: "社区",
        Profile: "个人资料",
        Messages: "私信",
        Online: "在线",
        "Shared picture": "私信图片",
        Comments: "评论",
        Feedback: "意见反馈",
        Connected: "已连接",
        Reconnecting: "重新连接中",
        "Display name": "昵称",
        "About me": "简介",
        "Public profile": "公开我的资料",
        Followers: "粉丝列表",
        Following: "关注列表",
        "Shared playlists": "分享的歌单",
        "Allow direct messages": "允许接收私信",
        "No contacts": "还没有公开的用户",
        "Follows you": "关注了你",
        Follow: "关注",
        Unfollow: "取消关注",
        "Clear history": "清空会话",
        "Clear only my history?": "仅清空我的聊天记录？",
        "No messages": "暂无消息",
        "Message recalled": "消息已撤回",
        Read: "已读",
        Sent: "已发送",
        Recall: "撤回",
        "Mark read": "标为已读",
        Message: "消息",
        Send: "发送",
        "Messaging disabled": "私信未开放",
        Older: "更早",
        Latest: "最新",
        Comment: "评论",
        Reply: "回复",
        Listener: "听众",
        "Like comment": "点赞评论",
        "New feedback": "提交反馈",
        "Edit feedback": "编辑反馈",
        "Liked songs": "喜欢的歌曲",
        "Recently played": "最近播放",
        "Most played": "常听歌曲",
        "Top artists": "常听歌手",
        "Top tracks": "热门歌曲",
        song: "歌曲",
        video: "音乐视频",
        playlist: "歌单",
        "Hot 50": "热歌榜",
        "Rising 50": "飙升榜",
        "New 50": "新歌榜",
        "Today (UTC)": "今日收听 (UTC)",
        min: "分钟",
        Updated: "更新于",
        "New playlist": "新建歌单",
        Create: "创建",
        Public: "公开",
        Private: "私密",
        Rename: "重命名",
        "Delete playlist": "删除歌单",
        "Delete playlist?": "确定删除歌单？",
        Like: "收藏",
        Unlike: "取消收藏",
        "Add to playlist": "添加到歌单",
        "Move up": "上移",
        "Move down": "下移",
        Remove: "移除",
        "No tracks yet": "暂无曲目",
        "Play next": "下一首播放",
        "Library changed. Refresh first.": "音乐库已变化，请先刷新。",
        "Search songs, artists or albums": "搜索歌曲、歌手或专辑",
        "Now playing": "正在播放",
        "New releases": "最新发布",
        "Editors’ picks": "编辑推荐",
        "Playlist square": "歌单广场",
        "Trending artists": "热门歌手",
        Categories: "分类字典",
        Genre: "曲风",
        Region: "地区",
        Tag: "标签",
        addGenre: "添加曲风",
        addRegion: "添加地区",
        addTag: "添加标签",
        removeCategory: "删除分类",
        curate: "维护推荐歌单",
        "Listen now": "立即播放",
        "Search results": "搜索结果",
        "No matches": "没有找到歌曲",
        Play: "播放",
        Pause: "暂停",
        "Sign out": "退出登录",
        "Your queue is empty": "队列为空",
        "No releases yet": "暂时没有新歌",
        "Start by publishing a track in Studio.": "先在工作台发布歌曲。",
        Album: "专辑",
        Artist: "歌手",
        Track: "歌曲",
        "Create draft": "创建草稿",
        Playlist: "歌单",
        "Play all": "播放全部",
        Publish: "发布",
        Preview: "试听",
        Catalog: "音乐库",
        Operations: "运营管理",
        Overview: "概览",
        Placements: "首页排期",
        Filters: "敏感词",
        Artists: "歌手管理",
        Albums: "专辑管理",
        removePlacement: "撤下推荐",
        removeTerm: "移除过滤词",
        blockTerm: "添加过滤词",
        renameArtist: "编辑歌手",
        renameAlbum: "编辑专辑",
        Label: "推荐标签",
        Start: "开始时间",
        End: "结束时间",
        Priority: "优先级",
        Schedule: "保存排期",
        Scheduled: "待生效",
        Expired: "已过期",
        schedule: "设置排期",
        Listeners: "用户",
        Jobs: "媒体任务",
        Audit: "审计",
        Tracks: "曲目管理",
        "Daily plays": "每日播放",
        Plays: "有效播放",
        "Open feedback": "待回复反馈",
        "Failed jobs": "失败任务",
        Playlists: "歌单",
        Enabled: "已启用",
        Disabled: "已禁用",
        Open: "待处理",
        Replied: "已回复",
        Hidden: "已隐藏",
        Visible: "可见",
        "Read only": "只读",
        "Apply changes?": "确认提交操作？",
        disable: "禁用",
        enable: "启用",
        revoke: "强制退出",
        reply: "回复",
        hide: "隐藏",
        restore: "恢复",
        retry: "重试",
        unpublish: "下架",
        publish: "发布",
        rename: "重命名",
        "No records": "暂无记录",
        "Select row": "选择行",
        "Action failed. Refresh first.": "操作失败，请刷新后重试。",
        draft: "草稿",
        Videos: "视频管理",
        hideVideo: "下架视频",
        showVideo: "上架视频",
        moveTrack: "移动草稿至专辑",
        retire: "移入回收站",
        recover: "恢复草稿",
        retired: "已移除",
        renameListener: "编辑公开昵称",
        "Replied feedback": "已回复反馈",
        "Category mix": "公开歌单分类分布",
        published: "已发布",
        failed: "失败",
        ready: "就绪",
        pending: "待上传",
        processing: "处理中",
        queued: "排队中",
        "Add artist": "添加歌手",
        "Add album": "添加专辑",
        "New track": "新建歌曲",
        "Track title": "歌曲名称",
        Save: "保存",
        Cancel: "取消",
        Close: "关闭",
        Next: "下一首",
        Previous: "上一首",
        "No lyrics": "暂无歌词",
        "Lyrics unavailable": "歌词加载失败",
        "Playback mode": "播放模式",
        "Repeat all": "列表循环",
        "Repeat one": "单曲循环",
        Shuffle: "随机播放",
        Seek: "播放进度",
        Volume: "音量",
        Audio: "音频",
        "Invalid video file": "视频文件无效。",
        "Music video": "音乐视频",
        Download: "下载",
        "Close video": "关闭视频",
        "Media unavailable": "媒体不可用",
        "Allow audio downloads": "允许下载音频",
        Cover: "封面",
        Lyrics: "歌词",
        Choose: "请选择",
        Published: "已发布",
        Draft: "草稿",
        "Verifying files…": "正在校验文件…",
        "Invalid audio file": "音频文件无效。",
        "Invalid cover file": "封面文件无效。",
        "Invalid lyrics file": "歌词文件无效。",
        Reload: "重新加载",
        "Playback failed. Try again.": "播放失败，请重试。",
        "Queue changed. Reload to sync.": "队列有变更，请刷新同步。",
        "Could not save queue. Try again.": "播放队列保存失败，请重试。",
        "Load failed": "加载失败",
        "No track selected": "还未选择歌曲",
        "All tracks": "全部歌曲",
        "Choose a track to begin": "选择歌曲开始播放",
        Refresh: "刷新",
        "Save failed. Check the fields and try again.":
          "保存失败，请检查输入并重试。",
      },
    },
  },
  interpolation: { escapeValue: false },
});
export function Brand({ studio = false }) {
  return (
    <strong className="brand">
      <AudioLines size={29} strokeWidth={2.6} />
      JM {studio ? "Studio" : "Music"}
    </strong>
  );
}
export function Tools({ logout }: { logout?: () => void }) {
  const { t, i18n } = useTranslation();
  const [dark, setDark] = useState(
    localStorage.theme
      ? localStorage.theme === "dark"
      : location.port !== "5174",
  );
  useEffect(() => {
    document.documentElement.dataset.theme = dark ? "dark" : "light";
    document.documentElement.lang = i18n.language;
  }, [dark, i18n, i18n.language]);
  return (
    <div className="tools">
      <button
        aria-label="Language"
        onClick={() => {
          localStorage.language = i18n.language === "en" ? "zh" : "en";
          void i18n.changeLanguage(localStorage.language);
        }}
      >
        <Languages />
      </button>
      <button
        aria-label="Theme"
        onClick={() => {
          localStorage.theme = dark ? "light" : "dark";
          setDark(!dark);
        }}
      >
        {dark ? <Sun /> : <Moon />}
      </button>
      {logout && (
        <button aria-label={t("Sign out")} onClick={logout}>
          <LogOut />
        </button>
      )}
    </div>
  );
}
export function Access({
  studio = false,
  children,
}: {
  studio?: boolean;
  children: (logout: () => void, user: Session) => ReactNode;
}) {
  const { t } = useTranslation();
  const [user, setUser] = useState<Session | null>();
  const [error, setError] = useState(false);
  const [busy, setBusy] = useState(false);
  const [challenge, setChallenge] = useState<{ id: string; url: string }>();
  async function refreshCode() {
    setBusy(true);
    try {
      setChallenge(await unwrap(api.POST("/registration-challenges")));
    } catch {
      setError(true);
    } finally {
      setBusy(false);
    }
  }
  function clear() {
    setChallenge(undefined);
    setSession();
    setUser(null);
    setError(false);
    cache.clear();
  }
  function accept(u: Session) {
    setSession(u);
    setUser(u);
  }
  useEffect(() => {
    window.addEventListener("session-expired", clear);
    void unwrap(api.GET("/me")).then(accept, (e) => {
      if (e instanceof Error && e.message === "unauthorized") clear();
      else setError(true);
    });
    return () => window.removeEventListener("session-expired", clear);
  }, []);
  if (user === undefined)
    return (
      <main className="login">
        <Brand studio={studio} />
        {error && (
          <p role="alert">
            {t("Load failed")}{" "}
            <button onClick={() => location.reload()}>{t("Reload")}</button>
          </p>
        )}
      </main>
    );
  if (user)
    return (
      <QueryClientProvider client={cache}>
        {children(() => {
          void unwrap(api.DELETE("/me")).then(clear, (e) => {
            // The expiry event already signed us out; do not show a login error.
            if (!(e instanceof Error && e.message === "unauthorized"))
              setError(true);
          });
        }, user)}
        {error && <p role="alert">{t("Load failed")}</p>}
      </QueryClientProvider>
    );
  return (
    <main className="login">
      <div className="print" aria-hidden="true">
        <div className="disc" />
        <div className="stamp">
          JM<span>01</span>
        </div>
        <small>SOUND STUDIES ∙ VOL. 01</small>
      </div>
      <section>
        <Tools />
        <form
          onSubmit={async (e) => {
            e.preventDefault();
            setBusy(true);
            setError(false);
            const f = new FormData(e.currentTarget);
            const body = {
              name: String(f.get("name")),
              password: String(f.get("password")),
            };
            try {
              if (challenge) {
                await unwrap(
                  api.POST("/registrations", {
                    body: {
                      ...body,
                      challenge: challenge.id,
                      answer: String(f.get("answer")),
                    },
                  }),
                );
                setChallenge(undefined);
              }
              accept(
                await unwrap(
                  api.POST(studio ? "/admin/sessions" : "/sessions", { body }),
                ),
              );
            } catch {
              setError(true);
              if (challenge) await refreshCode();
            } finally {
              setBusy(false);
            }
          }}
        >
          <Brand studio={studio} />
          <h1>
            {t(
              challenge
                ? "Register"
                : studio
                  ? "Welcome to Studio"
                  : "Sign in to listen",
            )}
          </h1>
          {challenge && (
            <small>
              {t(
                "Use 3–32 letters, digits or underscores and a password of at least 12 characters (max 72 bytes).",
              )}
            </small>
          )}
          <label>
            {t("Account")}
            <input
              required
              autoComplete="username"
              key={challenge ? "signup" : "login"}
              defaultValue={challenge ? "" : studio ? "admin" : "listener"}
              name="name"
            />
          </label>
          <label>
            {t("Password")}
            <input
              required
              key={challenge ? "new" : "current"}
              minLength={challenge ? 12 : undefined}
              autoComplete={challenge ? "new-password" : "current-password"}
              type="password"
              name="password"
            />
          </label>
          {challenge && (
            <>
              <button
                type="button"
                onClick={() => void refreshCode()}
                disabled={busy}
              >
                <img width="144" src={challenge.url} alt="" />
                {t("New code")}
              </button>
              <label>
                {t("Verification code")}
                <input
                  required
                  key={challenge.id}
                  name="answer"
                  pattern="[0-9]{6}"
                  inputMode="numeric"
                />
              </label>
            </>
          )}
          {error && (
            <p role="alert">
              {t(
                challenge
                  ? "Registration failed. Check the fields and code."
                  : "Could not sign in. Check the account and try again.",
              )}
            </p>
          )}
          <button disabled={busy} className="primary">
            {t(challenge ? "Register" : "Sign in")}
          </button>
          {!studio && (
            <button
              disabled={busy}
              type="button"
              onClick={() => {
                setError(false);
                if (challenge) setChallenge(undefined);
                else void refreshCode();
              }}
            >
              {t(challenge ? "Sign in" : "Register")}
            </button>
          )}
        </form>
      </section>
    </main>
  );
}
export function time(seconds: number) {
  if (!Number.isFinite(seconds)) return "0:00";
  return `${Math.floor(seconds / 60)}:${String(Math.floor(seconds % 60)).padStart(2, "0")}`;
}
