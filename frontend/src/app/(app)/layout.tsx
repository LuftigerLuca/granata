import { SiteHeader } from "@/components/navigation/site-header";

/** The pages behind the login, which all have the navigation. */
export default function AppLayout({ children }: LayoutProps<"/">) {
  return (
    <>
      <SiteHeader />
      {/* The target of the skip link. */}
      <div
        id="content"
        tabIndex={-1}
        className="flex flex-1 flex-col outline-none"
      >
        {children}
      </div>
    </>
  );
}
