"use client";

import { useState } from "react";
import Editor from "@monaco-editor/react";

export default function Home() {
  const [path, setPath] = useState("/users");
  const [method, setMethod] = useState("GET");
  const [jsonBody, setJsonBody] = useState(JSON.stringify([
    { id: 1, name: "John Doe", email: "john@example.com" },
    { id: 2, name: "Jane Smith", email: "jane@example.com" }
  ], null, 2));

  const [generatedUrl, setGeneratedUrl] = useState("");
  const [isLoading, setIsLoading] = useState(false);
  const [copied, setCopied] = useState(false);

  const handleGenerate = async () => {
    setIsLoading(true);
    setGeneratedUrl("");
    
    try {
      const res = await fetch("http://localhost:8080/api/mocks", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          method: method,
          path: path,
          response_body: jsonBody,
          status_code: 200,
        }),
      });

      const data = await res.json();
      setGeneratedUrl(data.mock_url);
    } catch (error) {
      console.error("Failed to create mock:", error);
      alert("Is the Go backend running on port 8080?");
    } finally {
      setIsLoading(false);
    }
  };

  const copyToClipboard = () => {
    navigator.clipboard.writeText(generatedUrl);
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
  };

  return (
    <main className="min-h-screen bg-slate-950 text-white p-8 flex flex-col items-center">
      <div className="w-full max-w-4xl pt-16">
        <h1 className="text-4xl font-bold mb-2 text-center">
          MockDrop <span className="text-indigo-500">MVP</span>
        </h1>
        <p className="text-slate-400 text-center mb-12">
          Paste JSON. Get a working API URL instantly.
        </p>

        <div className="grid grid-cols-1 md:grid-cols-4 gap-4 mb-6">
          {/* Method Selector */}
          <select 
            value={method} 
            onChange={(e) => setMethod(e.target.value)}
            className="bg-slate-900 border border-slate-700 rounded-lg px-4 py-3 text-sm focus:ring-2 focus:ring-indigo-500 outline-none"
          >
            <option>GET</option>
            <option>POST</option>
            <option>PUT</option>
            <option>DELETE</option>
          </select>

          {/* Path Input */}
          <input 
            type="text" 
            value={path} 
            onChange={(e) => setPath(e.target.value)}
            placeholder="/api/v1/users"
            className="md:col-span-3 bg-slate-900 border border-slate-700 rounded-lg px-4 py-3 text-sm font-mono focus:ring-2 focus:ring-indigo-500 outline-none"
          />
        </div>

        {/* Monaco Editor */}
        <div className="border border-slate-700 rounded-xl overflow-hidden h-96 mb-6">
          <Editor
            height="100%"
            defaultLanguage="json"
            value={jsonBody}
            theme="vs-dark"
            onChange={(value) => setJsonBody(value || "")}
            options={{
              minimap: { enabled: false },
              fontSize: 14,
              wordWrap: "on",
            }}
          />
        </div>

        {/* Action Button */}
        <button
          onClick={handleGenerate}
          disabled={isLoading}
          className="w-full bg-indigo-600 hover:bg-indigo-700 disabled:bg-slate-800 disabled:text-slate-500 text-white font-semibold py-4 rounded-lg transition-colors text-lg mb-8"
        >
          {isLoading ? "Generating..." : "Generate Mock URL"}
        </button>

        {/* Result Output */}
        {generatedUrl && (
          <div className="bg-slate-900 border border-green-500/30 rounded-xl p-6 flex flex-col sm:flex-row items-center justify-between gap-4">
            <div>
              <p className="text-xs text-green-400 font-semibold uppercase tracking-wider mb-1">Mock Active! Use this URL:</p>
              <p className="font-mono text-lg text-white break-all">{generatedUrl}</p>
            </div>
            <button
              onClick={copyToClipboard}
              className="bg-slate-950 hover:bg-slate-800 text-white px-6 py-2 rounded-lg border border-slate-700 transition whitespace-nowrap"
            >
              {copied ? "Copied!" : "Copy"}
            </button>
          </div>
        )}
      </div>
    </main>
  );
}