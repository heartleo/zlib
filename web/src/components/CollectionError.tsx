import { Link } from "react-router-dom";
import { Activity } from "lucide-react";
import { msg, useT } from "../api";
import { Button } from "./ui/button";
import { Illustration } from "./Illustration";

export function CollectionError({
  error,
  retry,
  compact,
}: {
  error: Error;
  retry: () => void;
  compact?: boolean;
}) {
  const t = useT();
  const account = error.message === "login_required";
  return (
    <div className="empty">
      {!compact && <Illustration name="network" />}
      <p role="alert">{msg(error.message)}</p>
      <div className="flex flex-wrap justify-center gap-2">
        <Button variant="outline" onClick={retry}>
          {t("Retry", "重试")}
        </Button>
        <Button asChild variant="subtle">
          <Link to={account ? "/settings/account" : "/doctor"}>
            {!account && <Activity size={15} aria-hidden="true" />}
            {account
              ? t("Account settings", "账号设置")
              : t("Check mirrors", "检测镜像")}
          </Link>
        </Button>
      </div>
    </div>
  );
}
