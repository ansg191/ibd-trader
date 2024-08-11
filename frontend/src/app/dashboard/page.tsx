import { Metadata } from "next";
import { createUserServiceClient } from "@/client/client";
import { getSession, withPageAuthRequired } from "@auth0/nextjs-auth0";
import Layout from "@/components/Layout/Layout";
import { redirect, RedirectType } from "next/navigation";
import { red } from "next/dist/lib/picocolors";

export const metadata: Metadata = {
  title: "IBD Trader Dashboard",
};

export default withPageAuthRequired(async function Dashboard() {
  const client = createUserServiceClient();

  const user = await getSession();
  if (!user) {
    redirect("/api/auth/login", RedirectType.replace);
  }

  const dbUser = await client.createUser({
    subject: user.user["sub"],
  });

  // Check if user has IBD credentials
  if (!dbUser.user || !dbUser.user.ibdUsername) {
    redirect("/new-user", RedirectType.replace);
  }

  return (
    <Layout>
      <h1>Dashboard</h1>
    </Layout>
  );
}, { returnTo: "/dashboard" });
