from fastapi import FastAPI, UploadFile, Form
from datetime import datetime
import json

app = FastAPI()

@app.get("/health")
def health():
    return {"status": "healthy", "provider": "mock", "mode": "development"}

@app.post("/extract")
async def extract(
    file: UploadFile,
    document_type: str = Form("receipt"),
    language: str = Form("fr"),
):
    # Return realistic mock data for any file
    mock_results = {
        "receipt": {
            "raw_text": "FACTURE No. 2026-04-001\\nFournisseur: Plomberie Express\\nMontant: 25 000 XOF\\nDate: 11/04/2026",
            "fields": {
                "vendor_name": {"value": "Plomberie Express", "confidence": 0.95},
                "invoice_number": {"value": "2026-04-001", "confidence": 0.92},
                "total_amount": {"value": 25000, "confidence": 0.88},
                "currency": {"value": "XOF", "confidence": 0.97},
                "date": {"value": "2026-04-11", "confidence": 0.90},
                "tax_amount": {"value": 0, "confidence": 0.85},
            },
            "pages": 1,
            "language": language,
            "provider": "mock",
        },
        "check": {
            "raw_text": "BANQUE NATIONALE D'INVESTISSEMENT\\nCheque BNI N° 0073141\\nPay: 150 000 XOF\\nDate: 11/04/2026",
            "fields": {
                "bank_name": {"value": "BNI", "confidence": 0.95},
                "cheque_number": {"value": "0073141", "confidence": 0.92},
                "amount_numeric": {"value": 150000, "confidence": 0.91},
                "currency": {"value": "XOF", "confidence": 0.97},
                "date": {"value": "2026-04-11", "confidence": 0.89},
                "payer_name": {"value": "Amadou Diop", "confidence": 0.85},
            },
            "pages": 1,
            "language": language,
            "provider": "mock",
        },
    }
    # Accept both "check" (canonical) and "cheque" (legacy)
    if document_type == "cheque":
        document_type = "check"
    result = mock_results.get(document_type, mock_results["receipt"])
    return result

@app.get("/metrics")
def metrics():
    return "# Mock OCR - no real metrics\nocr_mock_requests_total 0\n"
