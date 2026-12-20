import * as Dialog from "@radix-ui/react-dialog";
import { X } from "lucide-react";
import { useT } from "../api";
import { useDialogFocus } from "./ConfirmDialog";

export function HelpDialog({ close }: { close: () => void }) {
  const t = useT();
  const { initialFocus, ...focus } = useDialogFocus(close);
  const tips = [
    [
      t("Find an edition", "查找版本"),
      t(
        "Search by title, author or ISBN. Use Filters for languages, formats and publication years. Select an author in book details to search for more of their work.",
        "按书名、作者或 ISBN 搜索。用筛选器选择语言、格式和出版年份。点按图书详情里的作者，可以查找其他作品。",
      ),
    ],
    [
      t("Save a book", "收藏与下载"),
      t(
        "The heart saves a favorite on this server. Download to device saves a file on this computer or phone. Download to server keeps a separate copy. Open Commands and enter /files to manage saved copies.",
        "爱心将图书收藏到本服务器。「下载到本地」保存在当前电脑或手机，「下载到服务器」则在服务端保留副本。在命令面板输入 /files 可管理副本。",
      ),
    ],
    [
      t("Send to a reader", "发送到阅读器"),
      t(
        "Set up Kindle email, connect WeRead or enable OPDS in Settings. Sending a new book uses download quota. Reuse a saved copy to avoid another download.",
        "在设置中配置 Kindle 邮箱、授权微信读书或开启 OPDS。发送新书会消耗下载额度，发送已保存的副本可避免重复下载。",
      ),
    ],
  ];
  const shortcuts = [
    [
      t("Quick search and commands", "快速搜索与命令"),
      /Mac|iPhone|iPad/.test(navigator.platform) ? "⌘ K" : "Ctrl K",
      "/",
    ],
    [t("Previous or next search page", "搜索结果翻页"), "←", "→"],
    [t("Close a dialog", "关闭弹窗"), "Esc"],
    [t("Open help", "打开帮助"), "?"],
  ];
  return (
    <Dialog.Root open onOpenChange={(open) => !open && close()}>
      <Dialog.Portal>
        <Dialog.Overlay className="scrim" />
        <Dialog.Content
          className="modal-center help-dialog"
          aria-describedby={undefined}
          {...focus}
        >
          <div className="detail-topbar">
            <Dialog.Title>{t("Library guide", "使用帮助")}</Dialog.Title>
            <Dialog.Close
              ref={initialFocus}
              className="detail-close-btn"
              aria-label={t("Close", "关闭")}
            >
              <X size={18} aria-hidden="true" />
            </Dialog.Close>
          </div>
          <div className="help-text">
            {tips.map(([title, text]) => (
              <section key={title}>
                <h3>{title}</h3>
                <p>{text}</p>
              </section>
            ))}
            <section>
              <h3>{t("Keyboard shortcuts", "键盘快捷键")}</h3>
              <dl>
                {shortcuts.map(([name, ...keys]) => (
                  <div key={name}>
                    <dt>{name}</dt>
                    <dd>
                      {keys.map((key) => (
                        <kbd key={key} className="toolbar-kbd">
                          {key}
                        </kbd>
                      ))}
                    </dd>
                  </div>
                ))}
              </dl>
            </section>
          </div>
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  );
}
