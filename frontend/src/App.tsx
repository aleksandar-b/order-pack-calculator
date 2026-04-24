import {
  Calculator,
  CheckCircle2,
  Loader2,
  Package,
  Plus,
  Trash2,
} from "lucide-react"
import { FormEvent, useEffect, useMemo, useState } from "react"

import { Alert } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import type { ApiError, CalculateResponse, PackSizeResponse } from "@/types/api"

type Message = {
  text: string
  tone: "success" | "error"
}

async function readJSON<T extends object>(response: Response): Promise<T> {
  const payload = (await response.json()) as T | ApiError
  if (!response.ok) {
    const errorMessage =
      typeof payload === "object" && payload !== null && "error" in payload
        ? payload.error
        : "Request failed"
    throw new Error(errorMessage)
  }
  return payload as T
}

function formatNumber(value: number) {
  return new Intl.NumberFormat("en-US").format(value)
}

export default function App() {
  const [packSizes, setPackSizes] = useState<string[]>([])
  const [amount, setAmount] = useState("")
  const [result, setResult] = useState<CalculateResponse["result"] | null>(null)
  const [packMessage, setPackMessage] = useState<Message | null>(null)
  const [calculateMessage, setCalculateMessage] = useState<Message | null>(null)
  const [isLoading, setIsLoading] = useState(true)
  const [isSaving, setIsSaving] = useState(false)
  const [isCalculating, setIsCalculating] = useState(false)

  useEffect(() => {
    async function loadPackSizes() {
      try {
        const response = await fetch("/api/pack-sizes")
        const payload = await readJSON<PackSizeResponse>(response)
        setPackSizes(payload.pack_sizes.map(String))
      } catch (error) {
        setPackMessage({
          tone: "error",
          text:
            error instanceof Error
              ? error.message
              : "Failed to load pack sizes.",
        })
      } finally {
        setIsLoading(false)
      }
    }

    void loadPackSizes()
  }, [])

  const normalizedPackSizes = useMemo(
    () =>
      packSizes
        .map((value) => Number.parseInt(value.trim(), 10))
        .filter((value) => Number.isFinite(value)),
    [packSizes],
  )

  function updatePackSize(index: number, value: string) {
    setPackSizes((current) =>
      current.map((packSize, currentIndex) =>
        currentIndex === index ? value : packSize,
      ),
    )
  }

  function addPackSize() {
    setPackSizes((current) => [...current, ""])
  }

  function removePackSize(index: number) {
    if (packSizes.length <= 1) {
      setPackMessage({
        tone: "error",
        text: "At least one pack size is required.",
      })
      return
    }

    setPackSizes((current) =>
      current.filter((_, currentIndex) => currentIndex !== index),
    )
  }

  async function submitPackSizes(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setPackMessage(null)
    setIsSaving(true)

    try {
      const response = await fetch("/api/pack-sizes", {
        method: "PUT",
        headers: {
          "Content-Type": "application/json",
        },
        body: JSON.stringify({ pack_sizes: normalizedPackSizes }),
      })
      const payload = await readJSON<PackSizeResponse>(response)
      setPackSizes(payload.pack_sizes.map(String))
      setPackMessage({ tone: "success", text: "Pack sizes updated." })
    } catch (error) {
      setPackMessage({
        tone: "error",
        text:
          error instanceof Error ? error.message : "Failed to update pack sizes.",
      })
    } finally {
      setIsSaving(false)
    }
  }

  async function calculatePacks(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setCalculateMessage(null)
    setIsCalculating(true)

    try {
      const response = await fetch("/api/calculate", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
        },
        body: JSON.stringify({ amount: Number.parseInt(amount, 10) }),
      })
      const payload = await readJSON<CalculateResponse>(response)
      setResult(payload.result)
      setCalculateMessage({ tone: "success", text: "Calculation completed." })
    } catch (error) {
      setCalculateMessage({
        tone: "error",
        text: error instanceof Error ? error.message : "Calculation failed.",
      })
    } finally {
      setIsCalculating(false)
    }
  }

  return (
    <main className="container py-8 sm:py-10">
      <div className="mb-8 flex items-center gap-3">
        <div className="flex h-11 w-11 items-center justify-center rounded-md border bg-secondary">
          <Package className="h-6 w-6 text-primary" aria-hidden="true" />
        </div>
        <h1 className="text-3xl font-bold tracking-normal sm:text-4xl">
          Order Pack Calculator
        </h1>
      </div>

      <div className="grid gap-6 lg:grid-cols-[minmax(0,420px)_1fr]">
        <Card>
          <CardHeader>
            <CardTitle>Pack Sizes</CardTitle>
          </CardHeader>
          <CardContent>
            <form className="space-y-4" onSubmit={submitPackSizes}>
              <div className="space-y-3">
                {isLoading ? (
                  <div className="flex h-28 items-center justify-center rounded-md border border-dashed text-muted-foreground">
                    <Loader2
                      className="mr-2 h-4 w-4 animate-spin"
                      aria-hidden="true"
                    />
                    Loading
                  </div>
                ) : (
                  packSizes.map((packSize, index) => (
                    <div
                      className="grid grid-cols-[1fr_auto] items-center gap-2"
                      key={index}
                    >
                      <Input
                        aria-label={`Pack size ${index + 1}`}
                        min="1"
                        onChange={(event) =>
                          updatePackSize(index, event.target.value)
                        }
                        step="1"
                        type="number"
                        value={packSize}
                      />
                      <Button
                        aria-label={`Remove pack size ${index + 1}`}
                        title={`Remove pack size ${index + 1}`}
                        onClick={() => removePackSize(index)}
                        size="icon"
                        type="button"
                        variant="outline"
                      >
                        <Trash2 className="h-4 w-4" aria-hidden="true" />
                      </Button>
                    </div>
                  ))
                )}
              </div>

              {packMessage ? (
                <Alert
                  variant={
                    packMessage.tone === "error" ? "destructive" : "success"
                  }
                >
                  {packMessage.tone === "success" ? (
                    <CheckCircle2
                      className="mr-2 inline h-4 w-4"
                      aria-hidden="true"
                    />
                  ) : null}
                  {packMessage.text}
                </Alert>
              ) : null}

              <div className="flex flex-col gap-2 sm:flex-row">
                <Button
                  className="justify-center"
                  onClick={addPackSize}
                  type="button"
                  variant="outline"
                >
                  <Plus className="mr-2 h-4 w-4" aria-hidden="true" />
                  Add pack
                </Button>
                <Button disabled={isSaving || isLoading} type="submit">
                  {isSaving ? (
                    <Loader2
                      className="mr-2 h-4 w-4 animate-spin"
                      aria-hidden="true"
                    />
                  ) : null}
                  Update
                </Button>
              </div>
            </form>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>Calculate Order</CardTitle>
          </CardHeader>
          <CardContent>
            <form
              className="mb-5 grid gap-3 sm:grid-cols-[1fr_auto]"
              onSubmit={calculatePacks}
            >
              <div>
                <label
                  className="mb-2 block text-sm font-medium"
                  htmlFor="amount-input"
                >
                  Items
                </label>
                <Input
                  id="amount-input"
                  min="1"
                  onChange={(event) => setAmount(event.target.value)}
                  placeholder="263"
                  required
                  step="1"
                  type="number"
                  value={amount}
                />
              </div>
              <Button
                className="self-end"
                disabled={isCalculating}
                size="lg"
                type="submit"
              >
                {isCalculating ? (
                  <Loader2
                    className="mr-2 h-4 w-4 animate-spin"
                    aria-hidden="true"
                  />
                ) : (
                  <Calculator className="mr-2 h-4 w-4" aria-hidden="true" />
                )}
                Calculate
              </Button>
            </form>

            {calculateMessage ? (
              <Alert
                className="mb-5"
                variant={
                  calculateMessage.tone === "error" ? "destructive" : "success"
                }
              >
                {calculateMessage.tone === "success" ? (
                  <CheckCircle2
                    className="mr-2 inline h-4 w-4"
                    aria-hidden="true"
                  />
                ) : null}
                {calculateMessage.text}
              </Alert>
            ) : null}

            {result ? (
              <div className="mb-4 grid gap-3 sm:grid-cols-3">
                <div className="rounded-md border bg-secondary/60 p-3">
                  <div className="text-xs font-medium text-muted-foreground">
                    Requested
                  </div>
                  <div className="text-xl font-semibold">
                    {formatNumber(result.requested_items)}
                  </div>
                </div>
                <div className="rounded-md border bg-secondary/60 p-3">
                  <div className="text-xs font-medium text-muted-foreground">
                    Shipping
                  </div>
                  <div className="text-xl font-semibold">
                    {formatNumber(result.total_items)}
                  </div>
                </div>
                <div className="rounded-md border bg-secondary/60 p-3">
                  <div className="text-xs font-medium text-muted-foreground">
                    Packs
                  </div>
                  <div className="text-xl font-semibold">
                    {formatNumber(result.total_packs)}
                  </div>
                </div>
              </div>
            ) : null}

            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Pack</TableHead>
                  <TableHead>Quantity</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {result ? (
                  result.breakdown.map((item) => (
                    <TableRow key={item.size}>
                      <TableCell className="font-medium">
                        {formatNumber(item.size)}
                      </TableCell>
                      <TableCell>{formatNumber(item.quantity)}</TableCell>
                    </TableRow>
                  ))
                ) : (
                  <TableRow>
                    <TableCell
                      className="h-24 text-center text-muted-foreground"
                      colSpan={2}
                    >
                      No calculation yet.
                    </TableCell>
                  </TableRow>
                )}
              </TableBody>
            </Table>
          </CardContent>
        </Card>
      </div>
    </main>
  )
}
