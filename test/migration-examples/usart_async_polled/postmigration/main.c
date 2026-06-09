/***************************************************************************//**
 * @file main_s2.c
 *
 * @brief This project demonstrates use of the USART in polled mode. The main
 * loop waits until 80 characters or a carriage return are received and then
 * echos these back to the user.
 *******************************************************************************
 * # License
 * <b>Copyright 2021 Silicon Laboratories Inc. www.silabs.com</b>
 *******************************************************************************
 *
 * SPDX-License-Identifier: Zlib
 *
 * The licensor of this software is Silicon Laboratories Inc.
 *
 * This software is provided 'as-is', without any express or implied
 * warranty. In no event will the authors be held liable for any damages
 * arising from the use of this software.
 *
 * Permission is granted to anyone to use this software for any purpose,
 * including commercial applications, and to alter it and redistribute it
 * freely, subject to the following restrictions:
 *
 * 1. The origin of this software must not be misrepresented; you must not
 *    claim that you wrote the original software. If you use this software
 *    in a product, an acknowledgment in the product documentation would be
 *    appreciated but is not required.
 * 2. Altered source versions must be plainly marked as such, and must not be
 *    misrepresented as being the original software.
 * 3. This notice may not be removed or altered from any source distribution.
 *
 *******************************************************************************
 * # Evaluation Quality
 * This code has been minimally tested to ensure that it builds and is suitable 
 * as a demonstration for evaluation purposes only. This code will be maintained
 * at the sole discretion of Silicon Labs.
 ******************************************************************************/

#include "em_device.h"
#include "sl_hal_system_generic.h"
#include "sl_clock_manager.h"
#include "sl_device_peripheral.h"
#include "sl_hal_gpio.h"
#include "sl_hal_usart.h"

// BSP for board controller pin macros
#include "bsp.h"

// Size of the buffer for received data
#define BUFLEN  80

/**************************************************************************//**
 * @brief
 *    CMU initialization
 *****************************************************************************/
void initCMU(void)
{
  // Enable clock to GPIO and USART0
  sl_clock_manager_enable_bus_clock(SL_BUS_CLOCK_GPIO);
  sl_clock_manager_enable_bus_clock(SL_BUS_CLOCK_USART0);
}

/**************************************************************************//**
 * @brief
 *    GPIO initialization
 *****************************************************************************/
void initGPIO(void)
{
  // HAL uses an sl_gpio_t {port, pin} handle instead of separate port/pin args
  sl_gpio_t tx_pin = { .port = BSP_BCC_TXPORT, .pin = BSP_BCC_TXPIN };
  sl_gpio_t rx_pin = { .port = BSP_BCC_RXPORT, .pin = BSP_BCC_RXPIN };
  sl_gpio_t enable_pin = { .port = BSP_BCC_ENABLE_PORT, .pin = BSP_BCC_ENABLE_PIN };

  // Configure the USART TX pin to the board controller as an output
  sl_hal_gpio_set_pin_mode(&tx_pin, SL_GPIO_MODE_PUSH_PULL, true);

  // Configure the USART RX pin to the board controller as an input
  sl_hal_gpio_set_pin_mode(&rx_pin, SL_GPIO_MODE_INPUT, false);

  /*
   * Configure the BCC_ENABLE pin as output and set high.  This enables
   * the virtual COM port (VCOM) connection to the board controller and
   * permits serial port traffic over the debug connection to the host
   * PC.
   *
   * To disable the VCOM connection and use the pins on the kit
   * expansion (EXP) header, comment out the following line.
   */
  sl_hal_gpio_set_pin_mode(&enable_pin, SL_GPIO_MODE_PUSH_PULL, true);
}

/**************************************************************************//**
 * @brief
 *    USART0 initialization
 *****************************************************************************/
void initUSART0(void)
{
  // Default asynchronous initializer (115.2 Kbps, 8N1, no flow control)
  sl_hal_usart_async_init_t init = SL_HAL_USART_INIT_ASYNC_DEFAULT;

  // Route USART0 TX and RX to the board controller TX and RX pins
  GPIO->USARTROUTE[0].TXROUTE = (BSP_BCC_TXPORT << _GPIO_USART_TXROUTE_PORT_SHIFT)
            | (BSP_BCC_TXPIN << _GPIO_USART_TXROUTE_PIN_SHIFT);
  GPIO->USARTROUTE[0].RXROUTE = (BSP_BCC_RXPORT << _GPIO_USART_RXROUTE_PORT_SHIFT)
            | (BSP_BCC_RXPIN << _GPIO_USART_RXROUTE_PIN_SHIFT);

  // Enable RX and TX signals now that they have been routed
  GPIO->USARTROUTE[0].ROUTEEN = GPIO_USART_ROUTEEN_RXPEN | GPIO_USART_ROUTEEN_TXPEN;

  // Configure and enable USART0 (HAL enables the peripheral separately)
  sl_hal_usart_init_async(USART0, &init);
  sl_hal_usart_enable(USART0);
}

/**************************************************************************//**
 * @brief
 *    Main function
 *****************************************************************************/
int main(void)
{
  uint8_t buffer[BUFLEN];
  uint32_t i, j;

  // Chip errata
  sl_hal_system_init();

  // Initialize GPIO and USART0
  initCMU();
  initGPIO();
  initUSART0();

  while (1)
  {
    // Zero out buffer
    for (i = BUFLEN; i > 0; --i)
      buffer[i] = 0;

    // Receive BUFLEN characters unless a new line is received first
    do
    {
      // Wait for a character
      buffer[i] = sl_hal_usart_rx(USART0);

      // Exit loop on new line
      if (buffer[i] != '\r')
        i++;
      else
        break;
    }
    while (i < BUFLEN);

    // Output received characters
    for (j = 0; j < i; j++)
      sl_hal_usart_tx(USART0, buffer[j]);
  }
}
