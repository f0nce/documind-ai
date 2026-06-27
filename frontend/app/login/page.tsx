"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useForm } from "react-hook-form";
import { useState } from "react";
import { z } from "zod";
import { zodResolver } from "@hookform/resolvers/zod";
import { api, apiError } from "@/lib/api";
import { useAuthStore } from "@/lib/auth-store";

const schema = z.object({ email: z.string().email(), password: z.string().min(6) });
type Form = z.infer<typeof schema>;

export default function LoginPage() {
  const router = useRouter();
  const setToken = useAuthStore((s) => s.setToken);
  const [requestError, setRequestError] = useState("");
  const { register, handleSubmit, formState: { errors, isSubmitting } } = useForm<Form>({ resolver: zodResolver(schema) });
  async function onSubmit(values: Form) {
    try {
      setRequestError("");
      const { data } = await api.post("/api/auth/login", values);
      setToken(data.access_token, data.refresh_token);
      router.push("/dashboard");
    } catch (error) {
      setRequestError(apiError(error));
    }
  }
  return <main className="grid min-h-screen place-items-center p-6"><form onSubmit={handleSubmit(onSubmit)} className="card w-full max-w-md p-6"><h1 className="text-2xl font-bold">Welcome back</h1><input className="input mt-6" placeholder="Email" {...register("email")} />{errors.email && <p className="mt-1 text-sm text-rose-600">{errors.email.message}</p>}<input className="input mt-3" type="password" placeholder="Password" {...register("password")} />{errors.password && <p className="mt-1 text-sm text-rose-600">{errors.password.message}</p>}{requestError && <p className="mt-3 text-sm text-rose-600">{requestError}</p>}<button className="btn btn-primary mt-5 w-full" disabled={isSubmitting}>Login</button><p className="mt-4 text-sm text-slate-600">New here? <Link className="font-semibold text-brand" href="/register">Create account</Link></p></form></main>;
}
