import {Metadata} from "next";
import Link from "next/link";

export const metadata: Metadata = {
    title: "IBD Trader Dashboard",
}

export default function Dashboard() {
    return (
        <div>
            <h1>Dashboard</h1>
            <Link href="/api/auth/logout">Logout</Link>
        </div>
    )
}
