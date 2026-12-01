"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import { AlertCircle, ArrowLeft, CheckCheck, Search, Send, ShieldCheck } from "lucide-react";
import { SignInGate } from "@/components/auth/SignInGate";
import { AppHeader } from "@/components/shell/AppHeader";
import {
  conversations as fetchConversations,
  history,
  markRead,
  sendMessage,
  syncMessages,
  wsUrl,
  type ChatMessage,
  type ConversationItem,
} from "@/lib/backend";
import { useInboxStore } from "@/store/useInboxStore";
import { useSessionStore } from "@/store/useSessionStore";
import { useToastStore } from "@/store/useToastStore";

function clock(iso?: string | null) {
  if (!iso) return "";
  const date = new Date(iso);
  return date.toLocaleTimeString([], { hour: "numeric", minute: "2-digit" });
}

function Avatar({ url, name, size = 44 }: { url?: string; name: string; size?: number }) {
  if (url) {
    return (
      <img
        src={url}
        alt={name}
        className="rounded-full border border-surface-border object-cover"
        style={{ width: size, height: size }}
      />
    );
  }
  return (
    <div
      className="grid place-items-center rounded-full border border-surface-border bg-olive-light text-olive"
      style={{ width: size, height: size }}
    >
      <span className="font-serif text-sm">{name.slice(0, 1)}</span>
    </div>
  );
}

export default function MessagesPage() {
  const hydrated = useSessionStore((s) => s.hydrated);
  const authenticated = useSessionStore((s) => s.authenticated);
  const user = useSessionStore((s) => s.user);
  const toast = useToastStore();

  const [conversationsList, setConversationsList] = useState<ConversationItem[]>([]);
  const [active, setActive] = useState<ConversationItem | null>(null);
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [query, setQuery] = useState("");
  const [draft, setDraft] = useState("");
  const [loadingList, setLoadingList] = useState(false);
  const [loadingThread, setLoadingThread] = useState(false);
  const [sending, setSending] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const activeRef = useRef<ConversationItem | null>(null);
  const lastSeq = useRef(0);
  const wsRef = useRef<WebSocket | null>(null);
  const reconnectRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const bottomRef = useRef<HTMLDivElement | null>(null);

  const loadConversations = useCallback(async () => {
    try {
      setLoadingList(true);
      const data = await fetchConversations();
      const list = data.data ?? [];
      setConversationsList(list);
      const current = activeRef.current;
      if (current) {
        const updated = list.find((c) => c.id === current.id);
        if (updated) {
          activeRef.current = updated;
          setActive(updated);
        }
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not load conversations.");
    } finally {
      setLoadingList(false);
    }
  }, []);

  const openConversation = useCallback(
    async (conversation: ConversationItem) => {
      activeRef.current = conversation;
      setActive(conversation);
      setMessages([]);
      lastSeq.current = 0;
      setLoadingThread(true);
      setError(null);
      try {
        const data = await history(conversation.id, 0, 50);
        const list = data.data ?? [];
        setMessages(list);
        lastSeq.current = list.reduce((max, m) => Math.max(max, m.seq), 0);
        await markRead(conversation.id, lastSeq.current);
        void useInboxStore.getState().load();
        void loadConversations();
      } catch (err) {
        setError(err instanceof Error ? err.message : "Could not load this thread.");
      } finally {
        setLoadingThread(false);
      }
    },
    [loadConversations],
  );

  useEffect(() => {
    if (!authenticated) return;
    void loadConversations();
  }, [authenticated, loadConversations]);

  useEffect(() => {
    if (!authenticated || activeRef.current || !conversationsList.length) return;
    void openConversation(conversationsList[0]);
  }, [authenticated, conversationsList, openConversation]);

  // WebSocket for live delivery plus sync after reconnect.
  useEffect(() => {
    if (!authenticated) return;
    let closed = false;

    const applyIncoming = (incoming: ChatMessage[]) => {
      if (!incoming.length) return;
      const activeConversation = activeRef.current;
      if (!activeConversation) return;

      let highest = lastSeq.current;
      for (const message of incoming) {
        if (message.seq > highest) highest = message.seq;
      }
      lastSeq.current = highest;

      setMessages((prev) => {
        const next = [...prev];
        const ids = new Set(next.map((m) => m.id));
        for (const message of incoming) {
          if (ids.has(message.id)) continue;
          const localIndex = next.findIndex((m) => m.client_msg_id === message.client_msg_id);
          if (localIndex >= 0) next[localIndex] = message;
          else next.push(message);
          ids.add(message.id);
        }
        next.sort((a, b) => a.seq - b.seq);
        return next;
      });

      void markRead(activeConversation.id, highest).catch(() => {});
      void useInboxStore.getState().load();
    };

    const connect = () => {
      if (closed) return;
      const url = wsUrl();
      if (!url) return;
      const socket = new WebSocket(url);
      wsRef.current = socket;

      socket.onopen = async () => {
        const current = activeRef.current;
        if (!current) return;
        try {
          const delta = await syncMessages(current.id, lastSeq.current);
          applyIncoming(delta.messages ?? []);
        } catch {
          /* reconnect will try again */
        }
      };

      socket.onmessage = (event) => {
        try {
          const payload = JSON.parse(event.data);
          if (payload?.type !== "message.created" || !payload.message) return;
          const message = payload.message as ChatMessage;
          const current = activeRef.current;
          if (current && message.conversation_id === current.id) {
            applyIncoming([message]);
          } else {
            void loadConversations();
          }
        } catch {
          /* ignore malformed frames; sync is authoritative */
        }
      };

      socket.onclose = () => {
        wsRef.current = null;
        if (!closed) reconnectRef.current = setTimeout(connect, 2500);
      };
      socket.onerror = () => socket.close();
    };

    connect();
    return () => {
      closed = true;
      if (reconnectRef.current) clearTimeout(reconnectRef.current);
      wsRef.current?.close();
      wsRef.current = null;
    };
  }, [authenticated, loadConversations]);

  useEffect(() => {
    bottomRef.current?.scrollIntoView({ behavior: "smooth" });
  }, [messages.length]);

  async function send() {
    const text = draft.trim();
    const conversation = activeRef.current;
    if (!text || !conversation || sending) return;
    const clientMsgId = crypto.randomUUID();
    const optimistic: ChatMessage = {
      id: `local-${clientMsgId}`,
      conversation_id: conversation.id,
      sender_id: user?.id ?? "",
      client_msg_id: clientMsgId,
      seq: lastSeq.current + 1,
      content_type: "text",
      body: text,
      created_at: new Date().toISOString(),
      pending: true,
    };
    setMessages((prev) => [...prev, optimistic]);
    setDraft("");
    setSending(true);
    try {
      const result = await sendMessage(conversation.id, clientMsgId, text);
      setMessages((prev) =>
        prev.map((m) => (m.client_msg_id === clientMsgId ? result.message : m)),
      );
      lastSeq.current = Math.max(lastSeq.current, result.message.seq);
      void loadConversations();
    } catch (err) {
      setMessages((prev) =>
        prev.map((m) =>
          m.client_msg_id === clientMsgId ? { ...m, pending: false, failed: true } : m,
        ),
      );
      toast.show(err instanceof Error ? err.message : "Message could not be sent.", "error");
    } finally {
      setSending(false);
    }
  }

  async function retry(message: ChatMessage) {
    setMessages((prev) =>
      prev.map((m) =>
        m.client_msg_id === message.client_msg_id ? { ...m, pending: true, failed: false } : m,
      ),
    );
    try {
      const result = await sendMessage(message.conversation_id, message.client_msg_id, message.body);
      setMessages((prev) =>
        prev.map((m) => (m.client_msg_id === message.client_msg_id ? result.message : m)),
      );
      lastSeq.current = Math.max(lastSeq.current, result.message.seq);
    } catch (err) {
      setMessages((prev) =>
        prev.map((m) =>
          m.client_msg_id === message.client_msg_id ? { ...m, pending: false, failed: true } : m,
        ),
      );
      toast.show(err instanceof Error ? err.message : "Still could not send.", "error");
    }
  }

  const filtered = conversationsList.filter((c) =>
    c.display_name.toLowerCase().includes(query.toLowerCase()),
  );

  if (!hydrated) {
    return (
      <div className="min-h-screen">
        <AppHeader />
        <main className="mx-auto flex max-w-[1440px] items-center justify-center px-6 py-32">
          <div className="h-10 w-10 animate-spin rounded-full border-2 border-surface-border border-t-terracotta" />
        </main>
      </div>
    );
  }

  if (!authenticated) {
    return (
      <div className="min-h-screen">
        <AppHeader />
        <main className="mx-auto flex max-w-[1100px] justify-center px-6 py-14">
          <SignInGate />
        </main>
      </div>
    );
  }

  return (
    <div className="min-h-screen">
      <AppHeader />
      <main className="mx-auto h-[calc(100vh-68px)] max-w-[1440px]">
        <div className="flex h-full">
          <aside
            className={`w-full shrink-0 flex-col border-r border-surface-border bg-white lg:flex lg:w-[340px] ${
              active ? "hidden" : "flex"
            }`}
          >
            <div className="border-b border-surface-border p-5">
              <p className="eyebrow">Considered conversations</p>
              <h1 className="mt-1 font-serif text-[28px] leading-none tracking-tight text-obsidian">
                Messages
              </h1>
              <div className="relative mt-4">
                <Search size={14} className="absolute left-3 top-1/2 -translate-y-1/2 text-obsidian-light" />
                <input
                  value={query}
                  onChange={(event) => setQuery(event.target.value)}
                  placeholder="Search connections"
                  className="focus-ring w-full rounded-full border border-surface-border bg-surface-light py-2.5 pl-9 pr-3 text-[12px] text-obsidian placeholder:text-obsidian-light"
                />
              </div>
            </div>

            <div className="flex-1 overflow-y-auto">
              {loadingList && !conversationsList.length ? (
                <div className="space-y-3 p-4">
                  {[0, 1, 2].map((i) => (
                    <div key={i} className="h-16 animate-pulse rounded-2xl bg-surface-container" />
                  ))}
                </div>
              ) : filtered.length === 0 ? (
                <div className="p-6 text-center text-[12px] leading-relaxed text-obsidian-muted">
                  No conversations yet. Mutual interest opens a 24-hour window for the first note.
                </div>
              ) : (
                filtered.map((conversation) => {
                  const isActive = active?.id === conversation.id;
                  return (
                    <button
                      key={conversation.id}
                      type="button"
                      onClick={() => openConversation(conversation)}
                      className={`flex w-full items-center gap-3 border-b border-surface-border/70 px-4 py-3.5 text-left transition ${
                        isActive ? "bg-terracotta-light" : "hover:bg-surface-light"
                      }`}
                    >
                      <Avatar url={conversation.photo_url} name={conversation.display_name} />
                      <div className="min-w-0 flex-1">
                        <div className="flex items-center justify-between gap-2">
                          <span className="truncate text-[13px] font-semibold text-obsidian">
                            {conversation.display_name}
                          </span>
                          <span className="shrink-0 text-[10px] text-obsidian-light">
                            {clock(conversation.last_message_at)}
                          </span>
                        </div>
                        <p className="mt-0.5 truncate text-[11px] text-obsidian-muted">
                          {conversation.last_message || "Say something considered…"}
                        </p>
                      </div>
                      {conversation.unread_count > 0 && (
                        <span className="grid h-5 min-w-5 place-items-center rounded-full bg-terracotta px-1 text-[10px] font-semibold text-white">
                          {conversation.unread_count}
                        </span>
                      )}
                    </button>
                  );
                })
              )}
            </div>
          </aside>

          <section className={`flex-1 flex-col ${active ? "flex" : "hidden lg:flex"}`}>
            {active ? (
              <>
                <header className="flex items-center gap-3 border-b border-surface-border bg-white px-5 py-3">
                  <button
                    type="button"
                    onClick={() => {
                      setActive(null);
                      activeRef.current = null;
                    }}
                    className="focus-ring rounded-full p-2 text-obsidian-muted lg:hidden"
                    aria-label="Back to conversations"
                  >
                    <ArrowLeft size={16} />
                  </button>
                  <Avatar url={active.photo_url} name={active.display_name} size={40} />
                  <div className="min-w-0 flex-1">
                    <p className="truncate text-[13px] font-semibold text-obsidian">
                      {active.display_name}
                    </p>
                    <p className="flex items-center gap-1 text-[10px] text-olive">
                      <ShieldCheck size={11} /> Verified member
                    </p>
                  </div>
                  {active.expires_at && (
                    <span className="hidden rounded-full border border-olive-border bg-olive-light px-3 py-1.5 text-[10px] font-medium text-olive sm:inline-flex">
                      First-note window · 24h
                    </span>
                  )}
                </header>

                {error && (
                  <div className="flex items-center gap-2 border-b border-terracotta/20 bg-terracotta-light px-4 py-2 text-[11px] text-terracotta">
                    <AlertCircle size={13} /> {error}
                  </div>
                )}

                <div className="flex-1 overflow-y-auto bg-surface-light px-5 py-6">
                  <div className="mx-auto flex max-w-[720px] flex-col gap-2.5">
                    {loadingThread ? (
                      <div className="space-y-3">
                        {[0, 1, 2].map((i) => (
                          <div key={i} className="h-12 w-2/3 animate-pulse rounded-2xl bg-surface-container" />
                        ))}
                      </div>
                    ) : messages.length === 0 ? (
                      <div className="mx-auto mt-10 max-w-sm text-center">
                        <p className="font-serif text-2xl text-obsidian">A considered beginning</p>
                        <p className="mt-2 text-[12px] leading-relaxed text-obsidian-muted">
                          Mention something specific from {active.display_name}’s dossier. Thoughtful
                          first notes get thoughtful replies.
                        </p>
                      </div>
                    ) : (
                      messages.map((message) => {
                        const mine = message.sender_id === user?.id;
                        return (
                          <div
                            key={message.id}
                            className={`flex ${mine ? "justify-end" : "justify-start"}`}
                          >
                            <div
                              className={`max-w-[76%] rounded-2xl px-4 py-2.5 text-[13px] leading-relaxed ${
                                mine
                                  ? "rounded-br-md bg-terracotta text-white"
                                  : "rounded-bl-md border border-surface-border bg-white text-obsidian"
                              } ${message.failed ? "ring-1 ring-terracotta" : ""}`}
                            >
                              <p>{message.body}</p>
                              <div
                                className={`mt-1 flex items-center justify-end gap-1 text-[9px] ${
                                  mine ? "text-white/75" : "text-obsidian-light"
                                }`}
                              >
                                <span>{clock(message.created_at)}</span>
                                {mine &&
                                  (message.failed ? (
                                    <button
                                      type="button"
                                      onClick={() => retry(message)}
                                      className="underline underline-offset-2"
                                    >
                                      Retry
                                    </button>
                                  ) : message.pending ? (
                                    <span>◷</span>
                                  ) : message.read_at ? (
                                    <CheckCheck size={11} />
                                  ) : (
                                    <span>✓</span>
                                  ))}
                              </div>
                            </div>
                          </div>
                        );
                      })
                    )}
                    <div ref={bottomRef} />
                  </div>
                </div>

                <form
                  onSubmit={(event) => {
                    event.preventDefault();
                    void send();
                  }}
                  className="border-t border-surface-border bg-white px-4 py-3"
                >
                  <div className="mx-auto flex max-w-[720px] items-end gap-2">
                    <textarea
                      value={draft}
                      onChange={(event) => setDraft(event.target.value.slice(0, 4000))}
                      onKeyDown={(event) => {
                        if (event.key === "Enter" && !event.shiftKey) {
                          event.preventDefault();
                          void send();
                        }
                      }}
                      rows={1}
                      placeholder="Write with intention…"
                      className="focus-ring max-h-32 flex-1 resize-none rounded-xl border border-surface-border bg-surface-light px-3.5 py-2.5 text-[13px] text-obsidian placeholder:text-obsidian-light"
                    />
                    <button
                      type="submit"
                      disabled={sending || !draft.trim()}
                      className="focus-ring grid h-11 w-11 shrink-0 place-items-center rounded-full bg-terracotta text-white shadow-terracottaGlow transition hover:bg-terracotta-hover disabled:opacity-40"
                      aria-label="Send message"
                    >
                      <Send size={16} />
                    </button>
                  </div>
                </form>
              </>
            ) : (
              <div className="grid flex-1 place-items-center bg-surface-light">
                <div className="text-center">
                  <p className="font-serif text-2xl text-obsidian">Select a conversation</p>
                  <p className="mt-2 text-[12px] text-obsidian-muted">
                    Your matches and first-note windows live here.
                  </p>
                </div>
              </div>
            )}
          </section>
        </div>
      </main>
    </div>
  );
}
