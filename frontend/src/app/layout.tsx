import type { Metadata, Viewport } from "next";
import { Barlow_Condensed, Geist, Geist_Mono } from "next/font/google";
import "./globals.css";

const geistSans = Geist({
  variable: "--font-geist-sans",
  subsets: ["latin"],
});

const geistMono = Geist_Mono({
  variable: "--font-geist-mono",
  subsets: ["latin"],
});

// Narrow and strong, for the headings.
const barlowCondensed = Barlow_Condensed({
  variable: "--font-barlow-condensed",
  weight: ["600", "700"],
  subsets: ["latin", "latin-ext"],
});

export const metadata: Metadata = {
  title: "Granata",
  description: "Look up, prepare and share Counter-Strike 2 grenade lineups.",
};

export const viewport: Viewport = {
  colorScheme: "dark",
  // The background of the header, which the browser of a phone continues.
  themeColor: "#19212b",
};

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html
      lang="en"
      className={`${geistSans.variable} ${geistMono.variable} ${barlowCondensed.variable} dark h-full antialiased`}
    >
      {/* On paper it is no flex box, because browsers split those badly between pages. */}
      <body className="min-h-full flex flex-col print:block">{children}</body>
    </html>
  );
}
