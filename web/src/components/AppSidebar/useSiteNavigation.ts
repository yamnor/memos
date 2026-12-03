import { useInstance } from "@/contexts/InstanceContext";

// The server's canonical URL selects the site even when accessed through a preview tunnel.
const sites = new Map([
  ["https://notes.nory.jp", { parent: "nory.jp", section: "notes" }],
  ["https://blog.yamlab.jp", { parent: "yamlab.jp", section: "blog" }],
]);

export function useSiteNavigation() {
  const { profile } = useInstance();
  return sites.get(profile.instanceUrl.replace(/\/$/, ""));
}
