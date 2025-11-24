import { BrowserRouter, Routes, Route, Navigate } from "react-router-dom";
import GeneratorPage from "./pages/GeneratorPage";
import DocsPage from "./pages/DocsPage";

function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/" element={<GeneratorPage />} />
        <Route path="/docs/:docId" element={<DocsPage />} />
        <Route path="/docs" element={<Navigate to="/docs/readme" replace />} />
      </Routes>
    </BrowserRouter>
  );
}

export default App;
