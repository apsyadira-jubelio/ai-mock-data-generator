import { useEffect, useState } from "react";
import { useParams, Link } from "react-router-dom";
import ReactMarkdown from "react-markdown";
import remarkGfm from "remark-gfm";
import rehypeRaw from "rehype-raw";
import rehypeSanitize from "rehype-sanitize";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import {
  FileText,
  ArrowLeft,
  Book,
  Settings,
  Route,
  Code,
  Cloud,
  Container,
} from "lucide-react";

const docs = [
  { id: "readme", title: "README", file: "/docs/README.md", icon: Book },
  { id: "setup", title: "Setup Guide", file: "/docs/SETUP.md", icon: Settings },
  { id: "routing", title: "Routing", file: "/docs/ROUTING.md", icon: Route },
  {
    id: "endpoints",
    title: "Endpoints",
    file: "/docs/ENDPOINTS.md",
    icon: Code,
  },
  {
    id: "openrouter",
    title: "OpenRouter",
    file: "/docs/OPENROUTER.md",
    icon: Cloud,
  },
  { id: "docker", title: "Docker", file: "/docs/DOCKER.md", icon: Container },
];

export default function DocsPage() {
  const { docId } = useParams<{ docId: string }>();
  const [content, setContent] = useState<string>("");
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const currentDoc = docs.find((d) => d.id === docId) || docs[0];

  useEffect(() => {
    const loadDoc = async () => {
      setLoading(true);
      setError(null);

      try {
        const response = await fetch(currentDoc.file);
        if (!response.ok) {
          throw new Error(`Failed to load ${currentDoc.title}`);
        }
        const text = await response.text();
        setContent(text);
      } catch (err) {
        setError(
          err instanceof Error ? err.message : "Failed to load documentation"
        );
      } finally {
        setLoading(false);
      }
    };

    loadDoc();
  }, [currentDoc]);

  return (
    <div className="h-screen flex flex-col bg-white">
      {/* Header */}
      <div className="bg-white border-b border-gray-200 px-6 py-3">
        <div className="flex items-center justify-between">
          <div className="flex items-center gap-3">
            <FileText className="w-5 h-5 text-gray-900" />
            <h1 className="text-lg font-bold text-gray-900">Documentation</h1>
          </div>
          <Link to="/">
            <Button variant="outline" size="sm" className="h-8">
              <ArrowLeft className="w-4 h-4 mr-2" />
              Back to Generator
            </Button>
          </Link>
        </div>
      </div>

      {/* Main Content */}
      <div className="flex-1 flex overflow-hidden">
        {/* Sidebar */}
        <div className="w-64 border-r border-gray-200 bg-gray-50 p-4 overflow-auto">
          <nav className="space-y-1">
            {docs.map((doc) => {
              const Icon = doc.icon;
              const isActive = doc.id === currentDoc.id;

              return (
                <Link
                  key={doc.id}
                  to={`/docs/${doc.id}`}
                  className={`flex items-center gap-3 px-3 py-2 rounded-md text-sm transition-colors ${
                    isActive
                      ? "bg-gray-900 text-white"
                      : "text-gray-700 hover:bg-gray-200"
                  }`}
                >
                  <Icon className="w-4 h-4" />
                  {doc.title}
                </Link>
              );
            })}
          </nav>
        </div>

        {/* Content */}
        <div className="flex-1 overflow-auto bg-gradient-to-br from-gray-50 via-blue-50/30 to-purple-50/30">
          <div className="max-w-5xl mx-auto p-8">
            {loading && (
              <div className="flex items-center justify-center py-20">
                <div className="text-center">
                  <div className="inline-block animate-spin rounded-full h-12 w-12 border-4 border-gray-200 border-t-gray-900 mb-4"></div>
                  <p className="text-sm text-gray-600">
                    Loading documentation...
                  </p>
                </div>
              </div>
            )}

            {error && (
              <Card className="border-red-200 bg-red-50">
                <CardHeader>
                  <CardTitle className="text-red-800">
                    Error Loading Documentation
                  </CardTitle>
                </CardHeader>
                <CardContent>
                  <p className="text-sm text-red-600">{error}</p>
                </CardContent>
              </Card>
            )}

            {!loading && !error && (
              <div className="bg-white rounded-xl shadow-sm border border-gray-100 p-8 md:p-12">
                <article className="prose prose-slate max-w-none prose-headings:scroll-mt-20">
                  <ReactMarkdown
                    remarkPlugins={[remarkGfm]}
                    rehypePlugins={[rehypeRaw, rehypeSanitize]}
                    components={{
                      h1: ({ children }) => (
                        <h1 className="text-5xl font-bold text-gray-900 mb-8 mt-0 pb-4 border-b-2 border-gradient-to-r from-blue-500 to-purple-500 flex items-center gap-3">
                          {children}
                        </h1>
                      ),
                      h2: ({ children }) => (
                        <h2 className="text-3xl font-bold text-gray-900 mt-12 mb-5 flex items-center gap-3 pb-2 border-b border-gray-200">
                          {children}
                        </h2>
                      ),
                      h3: ({ children }) => (
                        <h3 className="text-2xl font-semibold text-gray-900 mt-10 mb-4 flex items-center gap-2">
                          {children}
                        </h3>
                      ),
                      h4: ({ children }) => (
                        <h4 className="text-xl font-semibold text-gray-800 mt-8 mb-3">
                          {children}
                        </h4>
                      ),
                      p: ({ children }) => (
                        <p className="text-gray-700 leading-7 mb-4">
                          {children}
                        </p>
                      ),
                      code: ({ className, children }: any) => {
                        const isInline = !className;
                        return isInline ? (
                          <code className="bg-red-50 text-red-700 px-2 py-0.5 rounded-md font-mono text-sm font-semibold border border-red-100">
                            {children}
                          </code>
                        ) : (
                          <code className="block bg-gradient-to-br from-gray-900 to-gray-800 text-gray-100 p-5 rounded-xl font-mono text-sm overflow-x-auto leading-7">
                            {children}
                          </code>
                        );
                      },
                      pre: ({ children }) => (
                        <pre className="!bg-transparent rounded-xl overflow-hidden mb-6 mt-4">
                          {children}
                        </pre>
                      ),
                      ul: ({ children }) => (
                        <ul className="list-disc list-outside ml-6 text-gray-700 mb-4 space-y-2">
                          {children}
                        </ul>
                      ),
                      ol: ({ children }) => (
                        <ol className="list-decimal list-outside ml-6 text-gray-700 mb-4 space-y-2">
                          {children}
                        </ol>
                      ),
                      li: ({ children }) => (
                        <li className="leading-7">{children}</li>
                      ),
                      a: ({ href, children }) => (
                        <a
                          href={href}
                          className="text-blue-600 hover:text-blue-800 underline font-medium"
                          target="_blank"
                          rel="noopener noreferrer"
                        >
                          {children}
                        </a>
                      ),
                      blockquote: ({ children }) => (
                        <blockquote className="border-l-4 border-blue-500 bg-gradient-to-r from-blue-50 to-transparent pl-6 pr-4 py-3 italic text-gray-700 my-6 rounded-r-lg">
                          {children}
                        </blockquote>
                      ),
                      table: ({ children }) => (
                        <div className="overflow-x-auto my-8 rounded-lg shadow-sm border border-gray-200">
                          <table className="min-w-full border-collapse">
                            {children}
                          </table>
                        </div>
                      ),
                      thead: ({ children }) => (
                        <thead className="bg-gradient-to-r from-gray-50 to-gray-100">
                          {children}
                        </thead>
                      ),
                      tbody: ({ children }) => (
                        <tbody className="bg-white divide-y divide-gray-200">
                          {children}
                        </tbody>
                      ),
                      tr: ({ children }) => (
                        <tr className="hover:bg-gray-50 transition-colors">
                          {children}
                        </tr>
                      ),
                      th: ({ children }) => (
                        <th className="border-b-2 border-gray-300 px-6 py-3 text-left font-semibold text-gray-900 bg-gray-50">
                          {children}
                        </th>
                      ),
                      td: ({ children }) => (
                        <td className="border-b border-gray-200 px-6 py-4 text-gray-700">
                          {children}
                        </td>
                      ),
                      hr: () => (
                        <hr className="my-12 border-0 h-px bg-gradient-to-r from-transparent via-gray-300 to-transparent" />
                      ),
                      strong: ({ children }) => (
                        <strong className="font-bold text-gray-900">
                          {children}
                        </strong>
                      ),
                      em: ({ children }) => (
                        <em className="italic text-gray-700">{children}</em>
                      ),
                    }}
                  >
                    {content}
                  </ReactMarkdown>
                </article>
              </div>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}
