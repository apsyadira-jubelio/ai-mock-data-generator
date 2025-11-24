import { useState } from "react";
import { Link } from "react-router-dom";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Label } from "@/components/ui/label";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { Loader2, Send, FileJson, BookOpen } from "lucide-react";

const API_URL = import.meta.env.VITE_API_URL || "http://localhost:8080";

interface GenerateResponse {
  url: string;
  data: any;
  method?: string;
  status_code?: number;
  app?: string;
  module?: string;
}

function GeneratorPage() {
  // Basic fields
  const [filename, setFilename] = useState("data.json");
  const [prompt, setPrompt] = useState("");
  const [app, setApp] = useState("");
  const [module, setModule] = useState("");

  // Endpoint configuration
  const [method, setMethod] = useState("GET");
  const [statusCode, setStatusCode] = useState("200");
  const [delayMs, setDelayMs] = useState("0");
  const [description, setDescription] = useState("");

  // Headers
  const [headers, setHeaders] = useState("");

  // State
  const [loading, setLoading] = useState(false);
  const [result, setResult] = useState<GenerateResponse | null>(null);
  const [error, setError] = useState<string | null>(null);

  const handleGenerate = async () => {
    if (!prompt.trim()) {
      setError("Please enter a prompt");
      return;
    }

    setLoading(true);
    setError(null);
    setResult(null);

    try {
      // Parse headers from JSON string
      let headersObj: Record<string, string> = {};
      if (headers.trim()) {
        try {
          headersObj = JSON.parse(headers);
        } catch (e) {
          setError("Invalid JSON in headers field");
          setLoading(false);
          return;
        }
      }

      const response = await fetch(`${API_URL}/api/generate`, {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
        },
        body: JSON.stringify({
          prompt: prompt.trim(),
          filename: filename.trim() || "data.json",
          app: app.trim(),
          module: module.trim(),
          method: method,
          status_code: parseInt(statusCode) || 200,
          headers: headersObj,
          delay_ms: parseInt(delayMs) || 0,
          description: description.trim(),
        }),
      });

      if (!response.ok) {
        const errorData = await response.json();
        throw new Error(errorData.error || "Failed to generate data");
      }

      const data: GenerateResponse = await response.json();
      setResult(data);
    } catch (err) {
      setError(err instanceof Error ? err.message : "An error occurred");
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="h-screen flex flex-col bg-white">
      {/* Header */}
      <div className="bg-white border-b border-gray-200 px-6 py-3">
        <div className="flex items-center justify-between">
          <div>
            <h1 className="text-lg font-bold text-gray-900">
              Mock Data Generator
            </h1>
            <p className="text-xs text-gray-600 mt-0.5">
              Generate realistic mock JSON data with AI
            </p>
          </div>
          <Link to="/docs/readme">
            <Button variant="outline" size="sm" className="h-8">
              <BookOpen className="w-4 h-4 mr-2" />
              Documentation
            </Button>
          </Link>
        </div>
      </div>

      {/* Main Content - 2 Panel Layout */}
      <div className="flex-1 flex overflow-hidden">
        {/* Left Panel - Request Configuration */}
        <div className="w-1/2 border-r border-gray-200 flex flex-col bg-white">
          <div className="p-4 flex-1 overflow-auto">
            <Tabs defaultValue="request" className="h-full flex flex-col">
              <TabsList className="w-full justify-start mb-3">
                <TabsTrigger value="request">Request</TabsTrigger>
                <TabsTrigger value="headers">Headers</TabsTrigger>
                <TabsTrigger value="config">Configuration</TabsTrigger>
              </TabsList>

              {/* Request Tab */}
              <TabsContent value="request" className="flex-1 space-y-3 mt-0">
                <div className="space-y-3">
                  {/* Filename */}
                  <div className="space-y-1.5">
                    <Label htmlFor="filename" className="text-sm">
                      Filename
                    </Label>
                    <Input
                      id="filename"
                      type="text"
                      placeholder="data.json"
                      value={filename}
                      onChange={(e) => setFilename(e.target.value)}
                      className="h-9"
                    />
                  </div>

                  {/* App */}
                  <div className="space-y-1.5">
                    <Label htmlFor="app" className="text-sm">
                      App / Team
                    </Label>
                    <Input
                      id="app"
                      type="text"
                      placeholder="user-service"
                      value={app}
                      onChange={(e) => setApp(e.target.value)}
                      className="h-9"
                    />
                  </div>

                  {/* Module */}
                  <div className="space-y-1.5">
                    <Label htmlFor="module" className="text-sm">
                      Module / Feature
                    </Label>
                    <Input
                      id="module"
                      type="text"
                      placeholder="auth"
                      value={module}
                      onChange={(e) => setModule(e.target.value)}
                      className="h-9"
                    />
                  </div>

                  {/* Prompt */}
                  <div className="space-y-1.5">
                    <Label htmlFor="prompt" className="text-sm">
                      Data Prompt *
                    </Label>
                    <Textarea
                      id="prompt"
                      placeholder="List of 5 users with name, email, and age..."
                      value={prompt}
                      onChange={(e) => setPrompt(e.target.value)}
                      rows={10}
                      className="resize-none font-mono text-xs"
                    />
                    <p className="text-xs text-gray-500">
                      Describe the data structure you want to generate
                    </p>
                  </div>
                </div>
              </TabsContent>

              {/* Headers Tab */}
              <TabsContent value="headers" className="flex-1 mt-0">
                <div className="space-y-1.5">
                  <Label htmlFor="headers" className="text-sm">
                    Headers (JSON Format)
                  </Label>
                  <Textarea
                    id="headers"
                    placeholder={
                      '{\n  "Cache-Control": "no-cache",\n  "X-API-Version": "v1"\n}'
                    }
                    value={headers}
                    onChange={(e) => setHeaders(e.target.value)}
                    rows={18}
                    className="resize-none font-mono text-xs"
                  />
                  <p className="text-xs text-gray-500">
                    Enter custom response headers as a JSON object
                  </p>
                </div>
              </TabsContent>

              {/* Configuration Tab */}
              <TabsContent value="config" className="flex-1 mt-0">
                <div className="space-y-3">
                  {/* Method */}
                  <div className="space-y-1.5">
                    <Label htmlFor="method" className="text-sm">
                      HTTP Method
                    </Label>
                    <select
                      id="method"
                      value={method}
                      onChange={(e) => setMethod(e.target.value)}
                      className="flex h-9 w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                    >
                      <option value="GET">GET</option>
                      <option value="POST">POST</option>
                      <option value="PUT">PUT</option>
                      <option value="PATCH">PATCH</option>
                      <option value="DELETE">DELETE</option>
                      <option value="OPTIONS">OPTIONS</option>
                    </select>
                  </div>

                  {/* Status Code */}
                  <div className="space-y-1.5">
                    <Label htmlFor="statusCode" className="text-sm">
                      Status Code
                    </Label>
                    <Input
                      id="statusCode"
                      type="number"
                      placeholder="200"
                      value={statusCode}
                      onChange={(e) => setStatusCode(e.target.value)}
                      min="100"
                      max="599"
                      className="h-9"
                    />
                  </div>

                  {/* Delay */}
                  <div className="space-y-1.5">
                    <Label htmlFor="delayMs" className="text-sm">
                      Response Delay (ms)
                    </Label>
                    <Input
                      id="delayMs"
                      type="number"
                      placeholder="0"
                      value={delayMs}
                      onChange={(e) => setDelayMs(e.target.value)}
                      min="0"
                      className="h-9"
                    />
                  </div>

                  {/* Description */}
                  <div className="space-y-1.5">
                    <Label htmlFor="description" className="text-sm">
                      Description
                    </Label>
                    <Textarea
                      id="description"
                      placeholder="Endpoint description..."
                      value={description}
                      onChange={(e) => setDescription(e.target.value)}
                      rows={6}
                      className="resize-none text-xs"
                    />
                  </div>
                </div>
              </TabsContent>
            </Tabs>
          </div>

          {/* Generate Button */}
          <div className="p-4 border-t border-gray-200 bg-white">
            {error && (
              <div className="mb-3 p-2 bg-red-50 border border-red-200 rounded-md">
                <p className="text-xs text-red-800">{error}</p>
              </div>
            )}
            <Button
              onClick={handleGenerate}
              disabled={loading}
              className="w-full h-9"
            >
              {loading ? (
                <>
                  <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                  Generating...
                </>
              ) : (
                <>
                  <Send className="mr-2 h-4 w-4" />
                  Generate Mock Data
                </>
              )}
            </Button>
          </div>
        </div>

        {/* Right Panel - Response */}
        <div className="w-1/2 flex flex-col bg-gray-50">
          <div className="p-4 border-b border-gray-200 bg-white">
            <div className="flex items-center justify-between">
              <div>
                <h2 className="text-sm font-semibold">Response</h2>
                <p className="text-xs text-gray-600">
                  Generated mock data preview
                </p>
              </div>
              {result && (
                <div className="flex items-center gap-2">
                  <span
                    className={`px-2 py-0.5 rounded text-xs font-medium ${
                      (result.status_code || 200) >= 200 &&
                      (result.status_code || 200) < 300
                        ? "bg-green-100 text-green-800"
                        : "bg-red-100 text-red-800"
                    }`}
                  >
                    {result.status_code || 200}
                  </span>
                  <span className="px-2 py-0.5 rounded text-xs font-medium bg-gray-900 text-white">
                    {result.method || "GET"}
                  </span>
                </div>
              )}
            </div>
          </div>

          <div className="flex-1 overflow-auto p-4">
            {!result && !loading && (
              <div className="flex items-center justify-center h-full">
                <div className="text-center text-gray-400">
                  <FileJson className="w-12 h-12 mx-auto mb-3 opacity-50" />
                  <p className="text-sm font-medium">No response yet</p>
                  <p className="text-xs mt-1">
                    Fill in the request details and click "Generate Mock Data"
                  </p>
                </div>
              </div>
            )}

            {loading && (
              <div className="flex items-center justify-center h-full">
                <div className="text-center">
                  <Loader2 className="w-10 h-10 mx-auto mb-3 animate-spin text-gray-900" />
                  <p className="text-sm font-medium">Generating mock data...</p>
                  <p className="text-xs text-gray-600 mt-1">
                    AI is creating your data
                  </p>
                </div>
              </div>
            )}

            {result && (
              <div className="space-y-3">
                {/* Endpoint URL */}
                <Card>
                  <CardHeader className="pb-2">
                    <CardTitle className="text-xs font-medium">
                      Endpoint URL
                    </CardTitle>
                  </CardHeader>
                  <CardContent>
                    <div className="flex items-center gap-2">
                      <Input
                        readOnly
                        value={`${API_URL}${result.url}`}
                        className="font-mono text-xs h-8"
                      />
                      <Button
                        variant="outline"
                        size="sm"
                        className="h-8"
                        onClick={() =>
                          window.open(`${API_URL}${result.url}`, "_blank")
                        }
                      >
                        Open
                      </Button>
                    </div>
                  </CardContent>
                </Card>

                {/* JSON Response */}
                <Card>
                  <CardHeader className="pb-2">
                    <CardTitle className="text-xs font-medium">
                      JSON Data
                    </CardTitle>
                  </CardHeader>
                  <CardContent>
                    <div className="bg-gray-900 rounded-md p-3 overflow-auto max-h-96">
                      <pre className="text-xs text-gray-100 font-mono">
                        {JSON.stringify(result.data, null, 2)}
                      </pre>
                    </div>
                  </CardContent>
                </Card>

                {/* Metadata */}
                {(result.app || result.module) && (
                  <Card>
                    <CardHeader className="pb-2">
                      <CardTitle className="text-xs font-medium">
                        Organization
                      </CardTitle>
                    </CardHeader>
                    <CardContent className="space-y-1">
                      {result.app && (
                        <div className="flex justify-between text-xs">
                          <span className="text-gray-600">App:</span>
                          <span className="font-mono">{result.app}</span>
                        </div>
                      )}
                      {result.module && (
                        <div className="flex justify-between text-xs">
                          <span className="text-gray-600">Module:</span>
                          <span className="font-mono">{result.module}</span>
                        </div>
                      )}
                    </CardContent>
                  </Card>
                )}
              </div>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}

export default GeneratorPage;
