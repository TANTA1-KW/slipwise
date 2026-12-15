"use client";

import { useEffect, useState } from "react";

type HealthResponse = {
  status: string;
  app: string;
  stack: string;
};

export default function HomePage() {
  const [health, setHealth] = useState<HealthResponse | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    fetch("/api/v1/health")
      .then(async (res) => {
        if (!res.ok) {
          throw new Error(`HTTP ${res.status}`);
        }
        return (await res.json()) as HealthResponse;
      })
      .then((data) => setHealth(data))
      .catch((err: unknown) => {
        setError(err instanceof Error ? err.message : "Connection failed");
      });
  }, []);

  return (
    <main className="mx-auto flex min-h-screen max-w-md flex-col justify-between px-4 py-6">
      <div className="space-y-6">
        <header className="flex items-center justify-between">
          <div>
            <p className="text-xs font-semibold uppercase tracking-wider text-emerald-600">
              SlipWise
            </p>
            <h1 className="text-2xl font-bold text-slate-900">
              รายรับ-รายจ่าย AI
            </h1>
          </div>
          <span
            className={`rounded-full px-3 py-1 text-xs font-medium ${
              health
                ? "bg-emerald-100 text-emerald-800"
                : error
                  ? "bg-rose-100 text-rose-800"
                  : "bg-slate-200 text-slate-700"
            }`}
          >
            {health
              ? `API: ${health.status} (${health.stack})`
              : error
                ? `API: ${error}`
                : "API: checking..."}
          </span>
        </header>

        <section className="rounded-2xl bg-white p-5 shadow-sm ring-1 ring-slate-200">
          <p className="text-sm text-slate-500">ยอดใช้จ่ายเดือนนี้ (ตัวอย่างโครง)</p>
          <p className="mt-1 text-3xl font-bold tracking-tight text-slate-900">
            ฿0.00
          </p>
          <div className="mt-4 h-2 w-full overflow-hidden rounded-full bg-slate-100">
            <div className="h-full w-0 rounded-full bg-emerald-500" />
          </div>
          <p className="mt-2 text-xs text-slate-500">
            พร้อมเชื่อมต่อโมดูล Auth, OCR Scan และ Budgets ในเฟสถัดไป
          </p>
        </section>

        <section className="grid grid-cols-2 gap-3">
          <div className="rounded-xl bg-white p-4 shadow-sm ring-1 ring-slate-200">
            <p className="text-xs text-slate-500">รายการล่าสุด</p>
            <p className="mt-1 text-sm font-semibold text-slate-800">
              ยังไม่มีรายการ
            </p>
          </div>
          <div className="rounded-xl bg-white p-4 shadow-sm ring-1 ring-slate-200">
            <p className="text-xs text-slate-500">งบประมาณ</p>
            <p className="mt-1 text-sm font-semibold text-slate-800">
              ยังไม่ตั้งค่า
            </p>
          </div>
        </section>
      </div>

      <footer className="sticky bottom-4 mt-8">
        <button
          type="button"
          className="w-full rounded-2xl bg-emerald-600 px-5 py-4 text-center text-base font-semibold text-white shadow-md transition hover:bg-emerald-700 active:scale-[0.99]"
        >
          สแกนสลิปด้วย AI (เร็วๆ นี้)
        </button>
      </footer>
    </main>
  );
}
