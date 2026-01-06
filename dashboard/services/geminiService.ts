// Copyright (c) 2024-2028 Fluxor Framework
// All rights reserved.
//
// This source code is proprietary and confidential.
// Unauthorized copying, modification, distribution, or use of this software,
// via any medium is strictly prohibited without the express written permission
// of Fluxor Framework.
//
// This code is provided as an example for demonstration purposes only.
// Redistribution or sharing of this source code is not permitted.
//
// License: Proprietary - All Rights Reserved
// For licensing inquiries, please contact: caokhang91@gmail.com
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
