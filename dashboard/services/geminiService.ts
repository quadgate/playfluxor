import { GoogleGenAI } from "@google/genai";
import { FLUXOR_SPEC } from "../constants";

let aiClient: GoogleGenAI | null = null;

const getAiClient = () => {
  if (!aiClient) {
    const apiKey = process.env.API_KEY;
    if (apiKey) {
      aiClient = new GoogleGenAI({ apiKey });
    } else {
      console.warn("API_KEY not found in environment variables");
    }
  }
  return aiClient;
};

export const askFluxorArchitect = async (question: string): Promise<string> => {
  const client = getAiClient();
  if (!client) {
    return "Error: API Key is missing. Please check your configuration.";
  }

  try {
    const response = await client.models.generateContent({
      model: "gemini-2.5-flash",
      contents: question,
      config: {
        systemInstruction: `You are the Lead Architect of Fluxor. 
        Your goal is to explain the Fluxor runtime to developers based strictly on the following specification.
        Be technical, precise, and authoritative. Do not invent features not listed in the spec.
        
        SPECIFICATION:
        ${FLUXOR_SPEC}`,
      }
    });

    return response.text || "I could not generate a response.";
  } catch (error) {
    console.error("Gemini API Error:", error);
    return "Error communicating with the Fluxor Architect AI. Please try again later.";
  }
};
